//go:build !windows

package broker

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeWG writes its arguments and standard input to files in dir.
func fakeWG(t *testing.T, dir string) string {
	t.Helper()
	script := filepath.Join(dir, "wg")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + dir + "/args'\ncat > '" + dir + "/stdin'\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

func TestNativeSetPSK(t *testing.T) {
	dir := t.TempDir()
	n := &Native{Command: fakeWG(t, dir), Synchronous: true}

	var peer [KeyLen]byte
	for i := range peer {
		peer[i] = byte(i)
	}
	var psk [KeyLen]byte
	for i := range psk {
		psk[i] = byte(0xA0 + i)
	}
	err := n.SetPSK(PeerConfig{Interface: "wg0", PeerID: peer, ExtraParams: []string{"persistent-keepalive", "25"}}, &psk)
	if err != nil {
		t.Fatal(err)
	}

	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	want := strings.Join([]string{
		"set", "wg0", "peer", base64.StdEncoding.EncodeToString(peer[:]),
		"preshared-key", "/dev/stdin", "persistent-keepalive", "25",
	}, "\n") + "\n"
	if string(args) != want {
		t.Fatalf("args:\n%s\nwant:\n%s", args, want)
	}
	stdin, _ := os.ReadFile(filepath.Join(dir, "stdin"))
	if string(stdin) != base64.StdEncoding.EncodeToString(psk[:]) {
		t.Fatalf("stdin = %q", stdin)
	}
}

func TestNativeAsyncWait(t *testing.T) {
	dir := t.TempDir()
	n := &Native{Command: fakeWG(t, dir)}
	var psk [KeyLen]byte
	if err := n.SetPSK(PeerConfig{Interface: "wg1"}, &psk); err != nil {
		t.Fatal(err)
	}
	n.Wait()
	if _, err := os.Stat(filepath.Join(dir, "stdin")); err != nil {
		t.Fatal(err)
	}
}

func TestNativeMissingCommand(t *testing.T) {
	n := &Native{Command: filepath.Join(t.TempDir(), "does-not-exist")}
	var psk [KeyLen]byte
	err := n.SetPSK(PeerConfig{Interface: "wg0"}, &psk)
	if err == nil || !strings.Contains(err.Error(), "Could not find wg command") {
		t.Fatalf("err = %v", err)
	}
}

func TestNativeFailingCommand(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "wg")
	os.WriteFile(script, []byte("#!/bin/sh\ncat >/dev/null\nexit 3\n"), 0o755)
	n := &Native{Command: script, Synchronous: true}
	var psk [KeyLen]byte
	if err := n.SetPSK(PeerConfig{Interface: "wg0"}, &psk); err == nil {
		t.Fatal("expected error from failing wg")
	}
}
