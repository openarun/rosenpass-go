// Command rp is the convenience frontend of Rosenpass, matching rp of
// rosenpass-rs: it generates keys and runs WireGuard with Rosenpass key
// exchanges.
//
//	rp [verbose] genkey PRIVATE_KEYS_DIR
//	rp [verbose] pubkey PRIVATE_KEYS_DIR PUBLIC_KEYS_DIR
//	rp [verbose] exchange PRIVATE_KEYS_DIR [dev DEV] [ip IP/CIDR] [listen IP:PORT] [peer ...]...
//	rp [verbose] exchange-config CONFIG_FILE
//	rp help
//
// genkey and pubkey work on every unix; exchange and exchange-config need to
// create a WireGuard device and only run on linux and freebsd.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"rosenpass-go/internal/wgdevice"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args, os.Stdout, os.Stderr, systemDeps()); err != nil {
		var ue *usageErr
		if errors.As(err, &ue) {
			fmt.Fprintln(os.Stderr, ue.text)
		} else {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(1)
	}
}

// run executes one rp command line; args[0] is the program name.
func run(ctx context.Context, args []string, stdout, stderr io.Writer, deps exchangeDeps) error {
	c, err := parseCLI(args, stderr)
	if err != nil {
		return err
	}
	setupLogging(c.verbose, stderr)

	switch cmd := c.command.(type) {
	case genKeyCmd:
		return genKey(cmd.privateKeysDir, stderr)
	case pubKeyCmd:
		return pubKey(cmd.privateKeysDir, cmd.publicKeysDir)
	case exchangeCmd:
		if !wgdevice.Supported {
			return &wgdevice.UnsupportedError{OS: goos}
		}
		opts := cmd.options
		opts.Verbose = c.verbose
		return exchange(ctx, &opts, deps)
	case exchangeConfigCmd:
		if !wgdevice.Supported {
			return &wgdevice.UnsupportedError{OS: goos}
		}
		data, err := os.ReadFile(cmd.configFile)
		if err != nil {
			return fmt.Errorf("cannot read config: %w", err)
		}
		opts, err := parseExchangeConfig(data)
		if err != nil {
			return fmt.Errorf("cannot parse config: %w", err)
		}
		opts.Verbose = opts.Verbose || c.verbose
		return exchange(ctx, opts, deps)
	case helpCmd:
		fmt.Fprintln(stdout, "Usage: rp [verbose] genkey|pubkey|exchange [ARGS]...")
		return nil
	}
	return nil
}

// setupLogging mirrors env_logger: the level comes from RUST_LOG, error by
// default; `verbose` shows info messages.
func setupLogging(verbose bool, w io.Writer) {
	level := slog.LevelError
	name := os.Getenv("RUST_LOG")
	if verbose {
		name = "info"
	}
	switch strings.ToLower(name) {
	case "off":
		level = slog.Level(100)
	case "warn":
		level = slog.LevelWarn
	case "info":
		level = slog.LevelInfo
	case "debug":
		level = slog.LevelDebug
	case "trace":
		level = slog.LevelDebug - 4
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})))
}

var goos = runtime.GOOS
