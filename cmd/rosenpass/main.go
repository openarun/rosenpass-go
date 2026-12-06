// Command rosenpass is the Go implementation of the Rosenpass post-quantum
// key exchange daemon, CLI-compatible with rosenpass-rs.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const version = "0.1.0-go"

// globalOptions are the options in front of the subcommand.
type globalOptions struct {
	level    string // from --log-level
	verbose  bool
	quiet    bool
	hasLevel bool

	apiOptions // --api-* and --psk-broker-* flags, see flags_api.go
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case err == nil || errors.Is(err, errHelp):
	default:
		var ue *usageError
		if errors.As(err, &ue) {
			fmt.Fprintf(os.Stderr, "error: %s\n\nFor more information, try '--help'.\n", ue.msg)
			os.Exit(2)
		}
		slog.Error(err.Error())
		os.Exit(1)
	}
}

// run executes one rosenpass command line (without the program name).
func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	var g globalOptions
	i := 0
loop:
	for ; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-v" || a == "--verbose":
			g.verbose = true
		case a == "-q" || a == "--quiet":
			g.quiet = true
		case a == "-h" || a == "--help":
			fmt.Fprint(stdout, usageText)
			return errHelp
		case a == "-V" || a == "--version":
			fmt.Fprintf(stdout, "rosenpass %s\n", version)
			return errHelp
		case a == "--log-level":
			if i+1 >= len(args) {
				return usagef("a value is required for '--log-level <LOG_LEVEL>' but none was supplied")
			}
			i++
			g.level, g.hasLevel = args[i], true
		case strings.HasPrefix(a, "--log-level="):
			g.level, g.hasLevel = strings.TrimPrefix(a, "--log-level="), true
		case a == "--generate-manpage" || a == "--print-completions" ||
			strings.HasPrefix(a, "--generate-manpage=") || strings.HasPrefix(a, "--print-completions="):
			return fmt.Errorf("%s is not supported by this implementation", strings.SplitN(a, "=", 2)[0])
		case a == "--":
			i++
			break loop
		case isAPIFlag(a):
			extra, _, err := g.apiOptions.parse(args, i)
			if err != nil {
				return err
			}
			i += extra
		case strings.HasPrefix(a, "-") && len(a) > 1:
			return usagef("unexpected argument '%s' found", a)
		default:
			break loop
		}
	}

	n := 0
	for _, b := range []bool{g.verbose, g.quiet, g.hasLevel} {
		if b {
			n++
		}
	}
	if n > 1 {
		return usagef("the argument '--verbose' cannot be used with '--quiet' or '--log-level'")
	}
	if err := setupLogging(g, stderr); err != nil {
		return err
	}

	if i >= len(args) {
		fmt.Fprint(stderr, usageText)
		return usagef("a subcommand is required")
	}
	return runCommand(ctx, &g.apiOptions, args[i], args[i+1:], stdout, stderr)
}

// setupLogging configures the default logger. As in rosenpass-rs, -v shows
// Info and above, -q Warn and above and the default is Error and above.
func setupLogging(g globalOptions, w io.Writer) error {
	level := slog.LevelError
	name := ""
	switch {
	case g.verbose:
		name = "info"
	case g.quiet:
		name = "warn"
	case g.hasLevel:
		name = g.level
	default:
		if env := os.Getenv("RUST_LOG"); env != "" {
			name = env
		}
	}
	if name != "" {
		switch strings.ToLower(name) {
		case "off":
			level = slog.Level(100)
		case "error":
			level = slog.LevelError
		case "warn":
			level = slog.LevelWarn
		case "info":
			level = slog.LevelInfo
		case "debug":
			level = slog.LevelDebug
		case "trace":
			level = slog.LevelDebug - 4
		default:
			if g.hasLevel {
				return usagef("invalid value '%s' for '--log-level <LOG_LEVEL>': expected one of off, error, warn, info, debug, trace", name)
			}
		}
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level})))
	return nil
}

// isAPIFlag reports whether a is one of the flags of apiOptions.
func isAPIFlag(a string) bool {
	if a == "-p" {
		return true
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(a, "--"), "=")
	if !strings.HasPrefix(a, "--") {
		return false
	}
	switch name {
	case "api-listen-path", "api-listen-fd", "api-stream-fd",
		"psk-broker-path", "psk-broker-fd", "psk-broker-spawn":
		return true
	}
	return false
}
