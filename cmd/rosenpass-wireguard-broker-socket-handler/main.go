// Command rosenpass-wireguard-broker-socket-handler exposes a privileged PSK
// broker process on a unix socket.
//
// It starts the broker (by default rosenpass-wireguard-broker-privileged),
// accepts connections, relays their length-prefixed SetPsk requests to the
// broker's standard input and sends the broker's responses back. Exactly one
// of --listen-path, --listen-fd and --stream-fd selects where clients come
// from. The command of the broker can be given after `--`.
//
// rosenpass --psk-broker-spawn starts this program with --stream-fd 3.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"

	"rosenpass-go/internal/api"
	"rosenpass-go/internal/broker"
)

const defaultCommand = "rosenpass-wireguard-broker-privileged"

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("rosenpass-wireguard-broker-socket-handler", flag.ContinueOnError)
	listenPath := fs.String("listen-path", "", "Where in the file-system to create the unix socket this broker will be listening for connections on")
	listenFD := fs.Int("listen-fd", -1, "File descriptor of a unix socket, already bound and listening, passed in by the calling process")
	streamFD := fs.Int("stream-fd", -1, "File descriptor of a unix stream socket, already connected, passed in by the calling process (e.g. from socketpair(2))")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if len(set) != 1 {
		return errors.New("exactly one of --listen-path, --listen-fd and --stream-fd is required")
	}
	command := fs.Args()
	if len(command) == 0 {
		command = []string{defaultCommand}
	}

	// Claim the socket before starting the broker.
	var listener *net.UnixListener
	var stream *net.UnixConn
	var err error
	switch {
	case set["listen-path"]:
		listener, err = api.ListenPath(*listenPath)
	case set["listen-fd"]:
		listener, err = api.ListenerFromFD(*listenFD)
	default:
		stream, err = api.ConnFromFD(*streamFD)
	}
	if err != nil {
		return err
	}

	up, stop, err := startBroker(command)
	if err != nil {
		return err
	}
	defer stop()

	if stream != nil {
		defer stream.Close()
		return up.ServeClient(stream)
	}

	defer listener.Close()
	for {
		c, err := listener.Accept()
		if err != nil {
			return err
		}
		go func() {
			defer c.Close()
			if err := up.ServeClient(c); err != nil {
				if errors.Is(err, broker.ErrUpstream) {
					// Without the underlying broker there is nothing to proceed with.
					slog.Error("Error in broker command handler", "err", err)
					os.Exit(1)
				}
				slog.Error("Error during connection processing", "err", err)
			}
		}()
	}
}

// startBroker runs the broker command and connects to its stdin and stdout.
// stop closes its input and waits for it.
func startBroker(command []string) (*broker.Upstream, func(), error) {
	path := command[0]
	if command[0] == defaultCommand {
		path = lookNextToSelf(command[0])
	}
	cmd := exec.Command(path, command[1:]...)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("could not start the broker %q: %w", path, err)
	}
	stop := func() {
		stdin.Close()
		io.Copy(io.Discard, stdout)
		cmd.Wait()
	}
	return broker.NewUpstream(stdin, stdout), stop, nil
}

// lookNextToSelf prefers the helper in PATH and falls back to the directory of
// this executable.
func lookNextToSelf(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if self, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(self), name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return name
}
