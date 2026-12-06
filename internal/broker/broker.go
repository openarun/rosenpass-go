// Package broker hands exchanged keys to WireGuard as pre-shared keys.
//
// The native broker mirrors rosenpass-rs' NativeUnixBroker: it runs
//
//	wg set <device> peer <peer-b64> preshared-key /dev/stdin [extra params...]
//
// and writes the base64 key to the standard input of the command. On Windows
// there is no /dev/stdin and `wg.exe` only ever calls fopen() on the key
// path, so the key is served through a private named pipe instead; see
// deliver_windows.go for the details and the residual risk.
//
// Besides the native broker, the package contains the client and server side
// of the PSK broker socket protocol of rosenpass-rs (wireguard_broker/api),
// which lets an unprivileged rosenpass process hand keys to a privileged
// helper; see msgs.go, client_unix.go and server.go.
package broker

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"runtime"
	"sync"
)

// KeyLen is the length of a WireGuard key and pre-shared key.
const KeyLen = 32

// PeerConfig says which WireGuard peer receives the key.
type PeerConfig struct {
	// Interface is the WireGuard device, e.g. "wg0".
	Interface string
	// PeerID is the WireGuard public key of the peer.
	PeerID [KeyLen]byte
	// ExtraParams are appended to the `wg set` command line.
	ExtraParams []string
}

// Broker sets pre-shared keys on WireGuard peers.
type Broker interface {
	SetPSK(cfg PeerConfig, psk *[KeyLen]byte) error
}

// Native runs the `wg` tool directly.
type Native struct {
	// Command is the wg executable; "wg" ("wg.exe" on Windows) if empty.
	Command string
	// Synchronous makes SetPSK wait for the command to finish and return
	// its error, instead of logging the outcome in the background.
	Synchronous bool

	wg sync.WaitGroup
}

// NewNative returns a broker running the `wg` command found in PATH.
func NewNative() *Native { return &Native{} }

// Wait blocks until all background `wg` invocations have finished.
func (n *Native) Wait() { n.wg.Wait() }

func (n *Native) command() string {
	if n.Command != "" {
		return n.Command
	}
	if runtime.GOOS == "windows" {
		return "wg.exe"
	}
	return "wg"
}

// errWGNotFound is what rosenpass-rs reports when it cannot run wg.
var errWGNotFound = errors.New("Could not find wg command")

// mapStartErr translates the error of exec.Cmd.Start.
func mapStartErr(err error) error {
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
		return errWGNotFound
	}
	return err
}

// SetPSK implements Broker.
func (n *Native) SetPSK(cfg PeerConfig, psk *[KeyLen]byte) error {
	peerB64 := base64.StdEncoding.EncodeToString(cfg.PeerID[:])
	key := []byte(base64.StdEncoding.EncodeToString(psk[:]))

	// build returns the wg arguments for the given key source: the argument
	// after `preshared-key`, i.e. a file path.
	build := func(keyArg string) []string {
		return append([]string{"set", cfg.Interface, "peer", peerB64, "preshared-key", keyArg}, cfg.ExtraParams...)
	}

	wait, err := startWG(n.command(), build, key)
	if err != nil {
		clear(key)
		return err
	}

	finish := func() error {
		defer clear(key)
		if err := wait(); err != nil {
			return fmt.Errorf("could not pass psk to wg: %w", err)
		}
		slog.Debug("successfully passed psk to wg")
		return nil
	}
	if n.Synchronous {
		return finish()
	}
	n.wg.Add(1)
	go func() {
		defer n.wg.Done()
		if err := finish(); err != nil {
			slog.Error(err.Error())
		}
	}()
	return nil
}

// wipeAndRemove overwrites the first size bytes of the file with zeros and
// deletes it. This is best effort: it does not defeat journaling file
// systems, snapshots or SSD wear levelling.
func wipeAndRemove(name string, size int) {
	if w, err := os.OpenFile(name, os.O_WRONLY, 0); err == nil {
		_, _ = w.Write(make([]byte, size))
		_ = w.Sync()
		_ = w.Close()
	}
	_ = os.Remove(name)
}

// writeTempKeyFile stores key in a new file with mode 0600 and returns its
// name and a function that wipes and removes it again. The function must be
// called on every path, also if wg could not be started.
func writeTempKeyFile(key []byte) (name string, cleanup func(), err error) {
	f, err := os.CreateTemp("", "rosenpass-psk-*")
	if err != nil {
		return "", nil, err
	}
	name = f.Name()
	cleanup = func() { wipeAndRemove(name, len(key)) }
	if _, err := f.Write(key); err != nil {
		f.Close()
		cleanup()
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		cleanup()
		return "", nil, err
	}
	return name, cleanup, nil
}
