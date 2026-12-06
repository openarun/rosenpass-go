package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"rosenpass-go/internal/appserver"
	"rosenpass-go/internal/broker"
	"rosenpass-go/internal/config"
	"rosenpass-go/internal/keyfile"
	"rosenpass-go/internal/protocol"
)

// errHelp is returned after help text was printed on request.
var errHelp = errors.New("help requested")

// usageError is a command line error; the exit code is 2 like clap's.
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return &usageError{fmt.Sprintf(format, a...)} }

// ---- flag parsing -----------------------------------------------------------

type flagSpec struct {
	short, long string
	takesValue  bool
}

type parsedFlags struct {
	values map[string]string // by long name
	bools  map[string]bool
	pos    []string
}

// parseFlags splits args into the given flags and positional arguments.
// Flags may be interleaved with positionals; "--" ends flag parsing.
func parseFlags(args []string, specs []flagSpec, stdout io.Writer, help string) (*parsedFlags, error) {
	out := &parsedFlags{values: map[string]string{}, bools: map[string]bool{}}
	find := func(name string, long bool) *flagSpec {
		for i := range specs {
			if (long && specs[i].long == name) || (!long && specs[i].short == name) {
				return &specs[i]
			}
		}
		return nil
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			out.pos = append(out.pos, args[i+1:]...)
			return out, nil
		case a == "-h" || a == "--help":
			fmt.Fprint(stdout, help)
			return nil, errHelp
		case strings.HasPrefix(a, "--"):
			name, val, hasVal := strings.Cut(a[2:], "=")
			sp := find(name, true)
			if sp == nil {
				return nil, usagef("unexpected argument '%s' found", a)
			}
			if !sp.takesValue {
				if hasVal {
					return nil, usagef("unexpected value for '--%s'", name)
				}
				out.bools[sp.long] = true
				continue
			}
			if !hasVal {
				if i+1 >= len(args) {
					return nil, usagef("a value is required for '--%s' but none was supplied", name)
				}
				i++
				val = args[i]
			}
			out.values[sp.long] = val
		case len(a) > 1 && a[0] == '-':
			sp := find(a[1:2], false)
			if sp == nil {
				return nil, usagef("unexpected argument '%s' found", a)
			}
			if !sp.takesValue {
				out.bools[sp.long] = true
				// Bundled boolean short flags, e.g. -fh.
				rest := a[2:]
				for _, c := range rest {
					s2 := find(string(c), false)
					if s2 == nil || s2.takesValue {
						return nil, usagef("unexpected argument '-%c' found", c)
					}
					out.bools[s2.long] = true
				}
				continue
			}
			if len(a) > 2 {
				out.values[sp.long] = strings.TrimPrefix(a[2:], "=")
				continue
			}
			if i+1 >= len(args) {
				return nil, usagef("a value is required for '-%s' but none was supplied", sp.short)
			}
			i++
			out.values[sp.long] = args[i]
		default:
			out.pos = append(out.pos, a)
		}
	}
	return out, nil
}

// ---- commands ---------------------------------------------------------------

func runCommand(ctx context.Context, ao *apiOptions, name string, args []string, stdout, stderr io.Writer) error {
	switch name {
	case "exchange-config":
		return cmdExchangeConfig(ctx, ao, args, stdout, stderr)
	case "exchange":
		return cmdExchange(ctx, ao, args, stdout, stderr)
	case "gen-config":
		return cmdGenConfig(args, stdout)
	case "gen-keys":
		return cmdGenKeys(args, stdout)
	case "validate":
		return cmdValidate(args, stdout, stderr)
	case "keygen":
		return cmdKeygen(args)
	case "help":
		fmt.Fprint(stdout, usageText)
		return nil
	default:
		return usagef("unrecognized subcommand '%s'", name)
	}
}

func cmdGenConfig(args []string, stdout io.Writer) error {
	f, err := parseFlags(args, []flagSpec{{"f", "force", false}}, stdout, genConfigHelp)
	if err != nil {
		return err
	}
	if len(f.pos) != 1 {
		return usagef("the following required arguments were not provided:\n  <CONFIG_FILE>")
	}
	path := f.pos[0]
	if !f.bools["force"] {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("config file %q already exists", path)
		}
	}
	return os.WriteFile(path, []byte(config.ExampleConfig), 0o644)
}

func cmdGenKeys(args []string, stdout io.Writer) error {
	f, err := parseFlags(args, []flagSpec{
		{"p", "public-key", true}, {"s", "secret-key", true}, {"f", "force", false},
	}, stdout, genKeysHelp)
	if err != nil {
		return err
	}
	if len(f.pos) > 1 {
		return usagef("unexpected argument '%s' found", f.pos[1])
	}

	var pkf, skf string
	switch {
	case len(f.pos) == 1:
		cfgPath := f.pos[0]
		if _, err := os.Stat(cfgPath); err != nil {
			return fmt.Errorf("config file %q does not exist", cfgPath)
		}
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return err
		}
		if cfg.Keypair == nil {
			return errors.New("Config file present, but no keypair is specified.")
		}
		pkf, skf = cfg.Keypair.PublicKey, cfg.Keypair.SecretKey
	case f.values["public-key"] != "" && f.values["secret-key"] != "":
		pkf, skf = f.values["public-key"], f.values["secret-key"]
	default:
		return errors.New("either a config-file or both public-key and secret-key file are required")
	}

	// Do not override something unintentionally.
	var problems []string
	if !f.bools["force"] {
		for _, c := range []struct{ kind, path string }{{"public-key", pkf}, {"secret-key", skf}} {
			if st, err := os.Stat(c.path); err == nil && st.Mode().IsRegular() {
				abs, err := filepath.EvalSymlinks(c.path)
				if err == nil {
					abs, err = filepath.Abs(abs)
				}
				if err != nil {
					return err
				}
				problems = append(problems, fmt.Sprintf("%s file %q exists, refusing to overwrite", c.kind, abs))
			}
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}

	return keyfile.GenerateAndSaveKeypair(skf, pkf)
}

// cmdKeygen is the deprecated `keygen public-key <PATH> private-key <PATH>`.
func cmdKeygen(args []string) error {
	slog.Warn("The 'keygen' command is deprecated. Please use the 'gen-keys' command instead.")
	var pk, sk string
	for i := 0; i < len(args); {
		switch args[i] {
		case "private-key", "secret-key":
			if i+1 < len(args) {
				sk = args[i+1]
			}
		case "public-key":
			if i+1 < len(args) {
				pk = args[i+1]
			}
		default:
			return fmt.Errorf("Unknown option `%s`", args[i])
		}
		i += 2
	}
	if sk == "" {
		return errors.New("private-key is required")
	}
	if pk == "" {
		return errors.New("public-key is required")
	}
	return keyfile.GenerateAndSaveKeypair(sk, pk)
}

func cmdValidate(args []string, stdout, stderr io.Writer) error {
	f, err := parseFlags(args, nil, stdout, validateHelp)
	if err != nil {
		return err
	}
	for _, file := range f.pos {
		cfg, err := config.Load(file)
		if err != nil {
			fmt.Fprintf(stderr, "%q is not valid: %v\n", file, err)
			continue
		}
		fmt.Fprintf(stderr, "%q is valid TOML and conforms to the expected schema\n", file)
		if err := cfg.Validate(); err != nil {
			fmt.Fprintf(stderr, "%q contains logical errors: '%v'\n", file, err)
		} else {
			fmt.Fprintf(stderr, "%q has passed all logical checks\n", file)
		}
	}
	return nil
}

func cmdExchangeConfig(ctx context.Context, ao *apiOptions, args []string, stdout, stderr io.Writer) error {
	f, err := parseFlags(args, nil, stdout, exchangeConfigHelp)
	if err != nil {
		return err
	}
	if len(f.pos) != 1 {
		return usagef("the following required arguments were not provided:\n  <CONFIG_FILE>")
	}
	path := f.pos[0]
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("config file '%q' does not exist", path)
	}
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	ao.applyTo(cfg)
	if err := cfg.CheckUsefulness(); err != nil {
		return err
	}
	return eventLoop(ctx, cfg, ao, stdout)
}

func cmdExchange(ctx context.Context, ao *apiOptions, args []string, stdout, stderr io.Writer) error {
	f, err := parseFlags(args, []flagSpec{{"c", "config-file", true}}, stdout, exchangeHelp)
	if err != nil {
		return err
	}
	if len(f.pos) == 0 {
		return usagef("the following required arguments were not provided:\n  <OWN_CONFIG> [PEERS]...")
	}
	cfg, err := config.ParseArgs(f.pos, func(m string) { slog.Warn(m) })
	if err != nil {
		return err
	}
	if p := f.values["config-file"]; p != "" {
		if err := cfg.Store(p); err != nil {
			return err
		}
		cfg.ConfigFilePath = p
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	ao.applyTo(cfg)
	if err := cfg.CheckUsefulness(); err != nil {
		return err
	}
	return eventLoop(ctx, cfg, ao, stdout)
}

// eventLoop starts the application server for the given configuration.
func eventLoop(ctx context.Context, cfg *config.Rosenpass, ao *apiOptions, stdout io.Writer) error {
	// Without a keypair the API supplies one later (CheckUsefulness made
	// sure that API sources exist).
	var sk, pk []byte
	if cfg.Keypair != nil {
		var err error
		if sk, err = keyfile.LoadSecretKey(cfg.Keypair.SecretKey); err != nil {
			return err
		}
		defer clear(sk)
		if pk, err = keyfile.LoadPublicKey(cfg.Keypair.PublicKey); err != nil {
			return err
		}
	}

	// The PSK broker: the native one, or a client of a broker process. It
	// sits behind a Swappable so that the AddPskBroker API call can replace it.
	initial, err := connectPSKBroker(ao)
	if err != nil {
		return err
	}
	wgBroker := broker.NewSwappable(initial)
	defer wgBroker.Close()

	srv, err := appserver.New(appserver.Options{
		SecretKey: sk,
		PublicKey: pk,
		Listen:    cfg.Listen,
		Verbose:   cfg.Verbosity == config.Verbose,
		Stdout:    stdout,
		API:       cfg.API,
		Broker:    wgBroker,
	})
	if err != nil {
		return err
	}
	clear(sk) // NewCryptoServer copied; drop the load buffer early
	defer srv.Close()

	for i := range cfg.Peers {
		pc, err := peerConfig(&cfg.Peers[i], wgBroker)
		if err != nil {
			return fmt.Errorf("peer %d: %w", i, err)
		}
		if _, err := srv.AddPeer(*pc); err != nil {
			return fmt.Errorf("peer %d: %w", i, err)
		}
	}
	for _, a := range srv.Addrs() {
		slog.Debug("listening", "addr", a)
	}
	return srv.Run(ctx)
}

func peerConfig(p *config.Peer, wgBroker broker.Broker) (*appserver.PeerConfig, error) {
	pc := &appserver.PeerConfig{}

	if p.PreSharedKey != nil {
		psk, err := keyfile.LoadSymKeyB64(*p.PreSharedKey)
		if err != nil {
			return nil, err
		}
		pc.PSK = psk
	}
	pk, err := keyfile.LoadPublicKey(p.PublicKey)
	if err != nil {
		return nil, err
	}
	pc.PublicKey = pk
	if p.KeyOut != nil {
		pc.Outfile = *p.KeyOut
	}
	if p.Endpoint != nil {
		pc.Endpoint = *p.Endpoint
	}

	switch p.ProtocolVersion {
	case config.V03:
		pc.Version = protocol.V03
	default:
		pc.Version = protocol.V02
	}

	if org, label, ok, err := p.OskOrgAndLabel(); err != nil {
		return nil, err
	} else if ok {
		pc.OSK = protocol.CustomOSKSeparator(org, label...)
	}

	if wg := p.WG; wg != nil {
		peerKey, err := config.DecodeWGPubkeyB64(wg.Peer)
		if err != nil {
			return nil, err
		}
		pc.Broker = &appserver.BrokerPeer{
			Broker: wgBroker,
			Config: broker.PeerConfig{Interface: wg.Device, PeerID: peerKey, ExtraParams: wg.ExtraParams},
		}
		if p.ProtocolVersion == config.V03 {
			if wg.OurWGPubkey == nil {
				return nil, errors.New("protocol version 03 but our_wg_pubkey is not set")
			}
			ours, err := config.DecodeWGPubkeyB64(*wg.OurWGPubkey)
			if err != nil {
				return nil, err
			}
			pc.WGBinding = &protocol.WireGuardKeyBinding{OurWGPubKey: ours, PeerWGPubKey: peerKey}
		}
	}
	return pc, nil
}
