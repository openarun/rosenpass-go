package main

import (
	"fmt"
	"io"
	"net/netip"
	"strconv"

	"rosenpass-go/internal/config"
)

// command is a parsed `rp` command.
type command interface{ isCommand() }

type genKeyCmd struct{ privateKeysDir string }

type pubKeyCmd struct{ privateKeysDir, publicKeysDir string }

type exchangeCmd struct{ options exchangeOptions }

type exchangeConfigCmd struct{ configFile string }

type helpCmd struct{}

func (genKeyCmd) isCommand()         {}
func (pubKeyCmd) isCommand()         {}
func (exchangeCmd) isCommand()       {}
func (exchangeConfigCmd) isCommand() {}
func (helpCmd) isCommand()           {}

// exchangePeer is a peer of `rp exchange`: a directory with the peer's public
// keys and optionally where to reach it.
type exchangePeer struct {
	// PublicKeysDir holds the peer's wgpk and pqpk (and optionally psk).
	PublicKeysDir string
	// Endpoint is the peer's rosenpass address; WireGuard uses its port + 1.
	Endpoint *netip.AddrPort
	// PersistentKeepalive is passed to WireGuard.
	PersistentKeepalive *uint32
	// AllowedIPs is a comma separated list of CIDRs.
	AllowedIPs *string
	// ProtocolVersion is the protocol version spoken with the peer.
	ProtocolVersion config.ProtocolVersion
}

// exchangeOptions are the options of `rp exchange`.
type exchangeOptions struct {
	Verbose        bool
	PrivateKeysDir string
	// Dev is the device name, "rosenpass0" if nil.
	Dev *string
	// IP is the address "ip/cidr" assigned to the device.
	IP *string
	// Listen is the rosenpass socket; WireGuard listens on port + 1.
	Listen *netip.AddrPort
	Peers  []exchangePeer
}

// cli is the result of parsing the arguments.
type cli struct {
	verbose bool
	command command
}

type commandType int

const (
	typeNone commandType = iota
	typeGenKey
	typePubKey
	typeExchange
	typeExchangeConfig
)

// usageErr carries the text printed for a command line error.
type usageErr struct{ text string }

func (e *usageErr) Error() string { return e.text }

// fatal builds the error for an argument that cannot be parsed. As in
// rosenpass-rs it quotes the usage of the offending command.
func fatal(note string, t commandType) error {
	var usage string
	switch t {
	case typeGenKey:
		usage = "Usage: rp genkey PRIVATE_KEYS_DIR"
	case typePubKey:
		usage = "Usage: rp pubkey PRIVATE_KEYS_DIR PUBLIC_KEYS_DIR"
	case typeExchange:
		usage = "Usage: rp exchange PRIVATE_KEYS_DIR [dev <device>] [ip <ip1>/<cidr1>] [listen <ip>:<port>] " +
			"[peer PUBLIC_KEYS_DIR [endpoint <ip>:<port>] [persistent-keepalive <interval>] " +
			"[allowed-ips <ip1>/<cidr1>[,<ip2>/<cidr2>]...]]..."
	case typeExchangeConfig:
		usage = "Usage: rp exchange-config <CONFIG_FILE>"
	default:
		usage = "Usage: rp [verbose] genkey|pubkey|exchange|exchange-config [ARGS]..."
	}
	return &usageErr{note + "\n" + usage}
}

// argStream is a peekable argument iterator.
type argStream struct {
	args []string
	pos  int
}

func (a *argStream) next() (string, bool) {
	if a.pos >= len(a.args) {
		return "", false
	}
	s := a.args[a.pos]
	a.pos++
	return s, true
}

func (a *argStream) peek() (string, bool) {
	if a.pos >= len(a.args) {
		return "", false
	}
	return a.args[a.pos], true
}

func parsePeer(args *argStream) (exchangePeer, error) {
	peer := exchangePeer{ProtocolVersion: config.V02}

	dir, ok := args.next()
	if !ok {
		return peer, fatal("Required positional argument: PUBLIC_KEYS_DIR", typeExchange)
	}
	peer.PublicKeysDir = dir

	for {
		x, ok := args.peek()
		// Break if the next peer is being defined.
		if !ok || x == "peer" {
			break
		}
		args.next()

		switch x {
		case "endpoint":
			v, ok := args.next()
			if !ok {
				return peer, fatal("endpoint option requires parameter", typeExchange)
			}
			addr, err := netip.ParseAddrPort(v)
			if err != nil {
				return peer, fatal("invalid parameter for endpoint option", typeExchange)
			}
			peer.Endpoint = &addr
		case "persistent-keepalive":
			v, ok := args.next()
			if !ok {
				return peer, fatal("persistent-keepalive option requires parameter", typeExchange)
			}
			ka, err := strconv.ParseUint(v, 10, 32)
			if err != nil {
				return peer, fatal("invalid parameter for persistent-keepalive option", typeExchange)
			}
			k := uint32(ka)
			peer.PersistentKeepalive = &k
		case "allowed-ips":
			v, ok := args.next()
			if !ok {
				return peer, fatal("allowed-ips option requires parameter", typeExchange)
			}
			peer.AllowedIPs = &v
		default:
			return peer, fatal("Unknown option "+x, typeExchange)
		}
	}
	return peer, nil
}

func parseExchangeOptions(args *argStream) (exchangeOptions, error) {
	var o exchangeOptions

	dir, ok := args.next()
	if !ok {
		return o, fatal("Required positional argument: PRIVATE_KEYS_DIR", typeExchange)
	}
	o.PrivateKeysDir = dir

	for {
		x, ok := args.next()
		if !ok {
			break
		}
		switch x {
		case "dev":
			v, ok := args.next()
			if !ok {
				return o, fatal("dev option requires parameter", typeExchange)
			}
			o.Dev = &v
		case "ip":
			v, ok := args.next()
			if !ok {
				return o, fatal("ip option requires parameter", typeExchange)
			}
			o.IP = &v
		case "listen":
			v, ok := args.next()
			if !ok {
				return o, fatal("listen option requires parameter", typeExchange)
			}
			addr, err := netip.ParseAddrPort(v)
			if err != nil {
				return o, fatal("invalid parameter for listen option", typeExchange)
			}
			o.Listen = &addr
		case "peer":
			peer, err := parsePeer(args)
			if err != nil {
				return o, err
			}
			o.Peers = append(o.Peers, peer)
		default:
			return o, fatal("Unknown option "+x, typeExchange)
		}
	}
	return o, nil
}

// parseCLI parses the arguments of rp; args[0] is the executable name.
func parseCLI(args []string, warn io.Writer) (*cli, error) {
	c := &cli{}
	s := &argStream{args: args}
	s.next() // skip executable name

	for {
		x, ok := s.next()
		if !ok {
			break
		}
		switch x {
		case "verbose":
			c.verbose = true
		case "explain":
			fmt.Fprintln(warn, "WARN: the explain argument is no longer supported")
		case "genkey":
			if c.command != nil {
				return nil, fatal("Too many commands supplied", typeNone)
			}
			dir, ok := s.next()
			if !ok {
				return nil, fatal("Required positional argument: PRIVATE_KEYS_DIR", typeGenKey)
			}
			c.command = genKeyCmd{privateKeysDir: dir}
		case "pubkey":
			if c.command != nil {
				return nil, fatal("Too many commands supplied", typeNone)
			}
			priv, ok := s.next()
			if !ok {
				return nil, fatal("Required positional argument: PRIVATE_KEYS_DIR", typePubKey)
			}
			pub, ok := s.next()
			if !ok {
				return nil, fatal("Required positional argument: PUBLIC_KEYS_DIR", typePubKey)
			}
			c.command = pubKeyCmd{privateKeysDir: priv, publicKeysDir: pub}
		case "exchange":
			if c.command != nil {
				return nil, fatal("Too many commands supplied", typeNone)
			}
			o, err := parseExchangeOptions(s)
			if err != nil {
				return nil, err
			}
			c.command = exchangeCmd{options: o}
		case "exchange-config":
			if c.command != nil {
				return nil, fatal("Too many commands supplied", typeNone)
			}
			file, ok := s.next()
			if !ok {
				return nil, fatal("Required position argument: CONFIG_FILE", typeExchangeConfig)
			}
			c.command = exchangeConfigCmd{configFile: file}
		case "help":
			c.command = helpCmd{}
		default:
			return nil, fatal("Unknown command "+x, typeNone)
		}
	}

	if c.command == nil {
		return nil, fatal("No command supplied", typeNone)
	}
	return c, nil
}
