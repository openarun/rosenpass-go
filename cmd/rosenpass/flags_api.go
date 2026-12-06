package main

import (
	"strconv"
	"strings"

	"rosenpass-go/internal/config"
)

// apiOptions are the command line flags of the opt-in unix socket API and of
// the out-of-process PSK broker (`experiment_api` in rosenpass-rs). Like all
// global options they are written in front of the subcommand.
//
//	--api-listen-path <PATH>   unix socket to create for the API (repeatable)
//	--api-listen-fd <FD>       already listening unix socket for the API (repeatable)
//	--api-stream-fd <FD>       already connected unix socket for the API (repeatable)
//	--psk-broker-path <PATH>   connect to the PSK broker socket at PATH
//	--psk-broker-fd <FD>       the PSK broker socket is already connected as FD
//	-p, --psk-broker-spawn     spawn rosenpass-wireguard-broker-socket-handler
//
// The three --psk-broker flags exclude each other.
type apiOptions struct {
	api config.API

	brokerPath  string
	hasPath     bool
	brokerFD    int
	hasFD       bool
	brokerSpawn bool
}

// brokerSource says how to reach the PSK broker.
type brokerSource int

const (
	brokerNative brokerSource = iota // run wg directly, no broker process
	brokerPath
	brokerFD
	brokerSpawn
)

func (o *apiOptions) brokerSource() brokerSource {
	switch {
	case o.hasPath:
		return brokerPath
	case o.hasFD:
		return brokerFD
	case o.brokerSpawn:
		return brokerSpawn
	}
	return brokerNative
}

// parse handles args[i] if it is one of the flags; extra is the number of
// further arguments consumed (a flag value). handled is false for other
// arguments.
func (o *apiOptions) parse(args []string, i int) (extra int, handled bool, err error) {
	a := args[i]
	if a == "-p" || a == "--psk-broker-spawn" {
		o.brokerSpawn = true
		return 0, true, o.checkBroker()
	}
	if !strings.HasPrefix(a, "--") {
		return 0, false, nil
	}
	name, val, hasVal := strings.Cut(a[2:], "=")
	var meta string
	switch name {
	case "api-listen-path":
		meta = "API_LISTEN_PATH"
	case "api-listen-fd":
		meta = "API_LISTEN_FD"
	case "api-stream-fd":
		meta = "API_STREAM_FD"
	case "psk-broker-path":
		meta = "PSK_BROKER_PATH"
	case "psk-broker-fd":
		meta = "PSK_BROKER_FD"
	case "psk-broker-spawn":
		if hasVal {
			return 0, true, usagef("unexpected value for '--psk-broker-spawn'")
		}
	default:
		return 0, false, nil
	}
	if !hasVal {
		if i+1 >= len(args) {
			return 0, true, usagef("a value is required for '--%s <%s>' but none was supplied", name, meta)
		}
		val = args[i+1]
		extra = 1
	}

	fd := func() (int, error) {
		n, err := strconv.ParseInt(val, 10, 32)
		if err != nil {
			reason := "invalid digit found in string"
			if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
				reason = "number too large to fit in target type"
			}
			return 0, usagef("invalid value '%s' for '--%s <%s>': %s", val, name, meta, reason)
		}
		return int(n), nil
	}

	switch name {
	case "api-listen-path":
		o.api.ListenPath = append(o.api.ListenPath, val)
	case "api-listen-fd":
		n, err := fd()
		if err != nil {
			return 0, true, err
		}
		o.api.ListenFD = append(o.api.ListenFD, n)
	case "api-stream-fd":
		n, err := fd()
		if err != nil {
			return 0, true, err
		}
		o.api.StreamFD = append(o.api.StreamFD, n)
	case "psk-broker-path":
		o.brokerPath, o.hasPath = val, true
	case "psk-broker-fd":
		n, err := fd()
		if err != nil {
			return 0, true, err
		}
		o.brokerFD, o.hasFD = n, true
	}
	if strings.HasPrefix(name, "psk-broker") {
		return extra, true, o.checkBroker()
	}
	return extra, true, nil
}

// checkBroker enforces that at most one PSK broker source is given.
func (o *apiOptions) checkBroker() error {
	var given []string
	if o.hasPath {
		given = append(given, "--psk-broker-path <PSK_BROKER_PATH>")
	}
	if o.hasFD {
		given = append(given, "--psk-broker-fd <PSK_BROKER_FD>")
	}
	if o.brokerSpawn {
		given = append(given, "--psk-broker-spawn")
	}
	if len(given) > 1 {
		return usagef("the argument '%s' cannot be used with '%s'", given[0], given[1])
	}
	return nil
}

// applyTo adds the API sources of the command line to the configuration, as
// rosenpass-rs' ApiCli::apply_to_config does.
func (o *apiOptions) applyTo(cfg *config.Rosenpass) {
	cfg.API.ListenPath = append(cfg.API.ListenPath, o.api.ListenPath...)
	cfg.API.ListenFD = append(cfg.API.ListenFD, o.api.ListenFD...)
	cfg.API.StreamFD = append(cfg.API.StreamFD, o.api.StreamFD...)
}
