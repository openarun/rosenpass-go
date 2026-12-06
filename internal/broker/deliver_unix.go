//go:build !windows

package broker

import (
	"log/slog"
	"os"
	"os/exec"
)

// startWG runs wg with the key on its standard input (`preshared-key
// /dev/stdin`); nothing touches the disk. The returned function waits for
// the command to finish.
func startWG(command string, build func(keyArg string) []string, key []byte) (func() error, error) {
	cmd := exec.Command(command, build("/dev/stdin")...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, mapStartErr(err)
	}
	if _, err := stdin.Write(key); err != nil {
		slog.Error("could not write psk to wg", "err", err)
	}
	stdin.Close()
	return cmd.Wait, nil
}
