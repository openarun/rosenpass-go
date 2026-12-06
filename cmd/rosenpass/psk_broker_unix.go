//go:build unix

package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"rosenpass-go/internal/api"
	"rosenpass-go/internal/broker"
)

const socketHandlerName = "rosenpass-wireguard-broker-socket-handler"

// connectPSKBroker connects to the PSK broker selected on the command line.
// For brokerNative it returns the native broker, which runs `wg` directly.
func connectPSKBroker(o *apiOptions) (broker.Broker, error) {
	switch o.brokerSource() {
	case brokerPath:
		c, err := net.Dial("unix", o.brokerPath)
		if err != nil {
			return nil, fmt.Errorf("could not connect to the PSK broker: %w", err)
		}
		return broker.NewClient(c), nil
	case brokerFD:
		c, err := api.ConnFromFD(o.brokerFD)
		if err != nil {
			return nil, fmt.Errorf("could not use the PSK broker socket: %w", err)
		}
		return broker.NewClient(c), nil
	case brokerSpawn:
		c, err := spawnPSKBroker()
		if err != nil {
			return nil, err
		}
		return broker.NewClient(c), nil
	}
	return broker.NewNative(), nil
}

// findHelper looks for a helper executable in PATH, then next to this one.
func findHelper(name string) (string, error) {
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	if self, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(self), name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("could not find %s in PATH or next to the rosenpass executable", name)
}

// spawnPSKBroker forms a socketpair, starts rosenpass-wireguard-broker-socket-handler
// with one end as its file descriptor 3 and returns the other end.
func spawnPSKBroker() (net.Conn, error) {
	path, err := findHelper(socketHandlerName)
	if err != nil {
		return nil, err
	}

	syscall.ForkLock.RLock()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err == nil {
		syscall.CloseOnExec(fds[0])
		syscall.CloseOnExec(fds[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, fmt.Errorf("could not create a socket pair: %w", err)
	}
	ours, theirs := os.NewFile(uintptr(fds[0]), "psk-broker"), os.NewFile(uintptr(fds[1]), "psk-broker-child")
	defer ours.Close()

	cmd := exec.Command(path, "--stream-fd", "3")
	cmd.ExtraFiles = []*os.File{theirs} // becomes file descriptor 3
	cmd.Stderr = os.Stderr
	err = cmd.Start()
	theirs.Close()
	if err != nil {
		return nil, fmt.Errorf("could not start the PSK broker: %w", err)
	}

	// Handle the PSK broker crashing.
	go func() {
		err := cmd.Wait()
		var ee *exec.ExitError
		switch {
		case err == nil:
			slog.Info("PSK broker exited.")
		case errors.As(err, &ee):
			slog.Error("PSK broker exited with an error", "status", ee.ProcessState.String())
		default:
			slog.Error("Wait on PSK broker process failed", "err", err)
		}
	}()

	c, err := net.FileConn(ours)
	if err != nil {
		return nil, err
	}
	return c, nil
}
