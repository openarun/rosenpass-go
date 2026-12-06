// Command rosenpass-wireguard-broker-privileged is the privileged half of the
// PSK broker: it reads length-prefixed SetPsk requests from its standard
// input, applies the pre-shared keys to WireGuard and writes a response to its
// standard output for every request. On Linux it talks netlink to the kernel
// (CAP_NET_ADMIN needed); elsewhere it runs `wg set`.
//
// It is meant to be started by rosenpass-wireguard-broker-socket-handler,
// which makes it reachable over a unix socket for the unprivileged rosenpass
// process.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"rosenpass-go/internal/broker"
)

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s\n\nReads PSK broker requests from stdin and answers on stdout.\n", os.Args[0])
		if os.Args[1] == "-h" || os.Args[1] == "--help" {
			return nil
		}
		return fmt.Errorf("unexpected argument %q", os.Args[1])
	}
	inner, err := broker.NewPrivileged()
	if err != nil {
		return err
	}
	return broker.NewServer(inner).Serve(os.Stdin, os.Stdout)
}
