package main

import (
	"bytes"
	"crypto/ecdh"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"rosenpass-go/internal/keyfile"
)

// McEliece key generation is slow: all tests share one generated key set.
var (
	sharedOnce sync.Once
	sharedDir  string
	sharedErr  error
)

func sharedKeys(t *testing.T) string {
	t.Helper()
	sharedOnce.Do(func() {
		sharedDir, sharedErr = os.MkdirTemp("", "rp-keys-")
		if sharedErr != nil {
			return
		}
		sharedDir = filepath.Join(sharedDir, "private")
		sharedErr = genKey(sharedDir, os.Stderr)
	})
	if sharedErr != nil {
		t.Fatal(sharedErr)
	}
	return sharedDir
}

func TestMain(m *testing.M) {
	code := m.Run()
	if sharedDir != "" {
		os.RemoveAll(filepath.Dir(sharedDir))
	}
	os.Exit(code)
}

func TestGenKeyLayout(t *testing.T) {
	dir := sharedKeys(t)

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() || info.Mode().Perm() != 0o700 {
		t.Errorf("private dir mode = %v", info.Mode())
	}

	if _, err := keyfile.LoadPublicKey(filepath.Join(dir, "pqpk")); err != nil {
		t.Errorf("pqpk: %v", err)
	}
	if _, err := keyfile.LoadSecretKey(filepath.Join(dir, "pqsk")); err != nil {
		t.Errorf("pqsk: %v", err)
	}
	if _, err := keyfile.LoadSymKeyB64(filepath.Join(dir, "wgsk")); err != nil {
		t.Errorf("wgsk: %v", err)
	}

	for name, want := range map[string]os.FileMode{"wgsk": 0o600, "pqsk": 0o600, "pqpk": 0o644} {
		fi, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && fi.Mode().Perm() != want {
			t.Errorf("%s mode = %v, want %v", name, fi.Mode().Perm(), want)
		}
	}
	wgsk, _ := os.ReadFile(filepath.Join(dir, "wgsk"))
	if len(wgsk) != 44 {
		t.Errorf("wgsk is %d bytes, want 44 (base64 of 32 bytes)", len(wgsk))
	}
}

func TestGenKeyDoesNotOverwrite(t *testing.T) {
	dir := sharedKeys(t)
	before := map[string][]byte{}
	for _, n := range []string{"wgsk", "pqsk", "pqpk"} {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			t.Fatal(err)
		}
		before[n] = b
	}

	var stderr bytes.Buffer
	if err := genKey(dir, &stderr); err != nil {
		t.Fatal(err)
	}
	for n, b := range before {
		after, _ := os.ReadFile(filepath.Join(dir, n))
		if !bytes.Equal(b, after) {
			t.Errorf("%s was overwritten", n)
		}
	}
	if !strings.Contains(stderr.String(), "WireGuard secret key already exists") ||
		!strings.Contains(stderr.String(), "Rosenpass keys already exist") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestGenKeyRejectsBadPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no unix permissions")
	}
	dir := filepath.Join(t.TempDir(), "keys")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Mkdir is subject to the umask.
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	err := genKey(dir, os.Stderr)
	if err == nil || !strings.Contains(err.Error(), "incorrect permissions") {
		t.Fatalf("err = %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("keys were generated in a directory with wrong permissions")
	}
}

func TestPubKey(t *testing.T) {
	priv := sharedKeys(t)
	pub := filepath.Join(t.TempDir(), "public")

	if err := pubKey(priv, pub); err != nil {
		t.Fatal(err)
	}

	// pqpk is a plain copy.
	a, _ := os.ReadFile(filepath.Join(priv, "pqpk"))
	b, err := os.ReadFile(filepath.Join(pub, "pqpk"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Error("public pqpk differs from private pqpk")
	}

	// wgpk is the X25519 public key of wgsk.
	wgsk, err := keyfile.LoadSymKeyB64(filepath.Join(priv, "wgsk"))
	if err != nil {
		t.Fatal(err)
	}
	k, err := ecdh.X25519().NewPrivateKey(wgsk[:])
	if err != nil {
		t.Fatal(err)
	}
	wgpkText, err := os.ReadFile(filepath.Join(pub, "wgpk"))
	if err != nil {
		t.Fatal(err)
	}
	if want := base64.StdEncoding.EncodeToString(k.PublicKey().Bytes()); string(wgpkText) != want {
		t.Errorf("wgpk = %q, want %q", wgpkText, want)
	}

	// Nothing but the public files, and no secrets.
	entries, _ := os.ReadDir(pub)
	if len(entries) != 2 {
		t.Errorf("public dir has %d entries, want 2", len(entries))
	}
	if runtime.GOOS != "windows" {
		for _, e := range entries {
			fi, _ := e.Info()
			if fi.Mode().Perm() != 0o644 {
				t.Errorf("%s mode = %v, want 0644", e.Name(), fi.Mode().Perm())
			}
		}
	}

	// The directory must be new.
	if err := pubKey(priv, pub); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("second pubkey err = %v", err)
	}
}

func TestPubKeyMissingPrivateKeysLeavesNothing(t *testing.T) {
	pub := filepath.Join(t.TempDir(), "public")
	if err := pubKey(t.TempDir(), pub); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(pub); err == nil {
		t.Error("public dir was created despite error")
	}
}

func TestWGPublicKeyVector(t *testing.T) {
	// RFC 7748, section 6.1: Alice.
	sk, _ := hexDecode("77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a")
	want, _ := hexDecode("8520f0098930a754748b7ddcb43ef75a0dbf3a0d26381af4eba4a98eaa9b4e6a")
	var s [32]byte
	copy(s[:], sk)
	got, err := wgPublicKey(&s)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got[:], want) {
		t.Errorf("got %x, want %x", got, want)
	}
}

func hexDecode(s string) ([]byte, error) {
	out := make([]byte, len(s)/2)
	for i := range out {
		var v byte
		for _, c := range s[2*i : 2*i+2] {
			v <<= 4
			switch {
			case c >= '0' && c <= '9':
				v |= byte(c - '0')
			default:
				v |= byte(c-'a') + 10
			}
		}
		out[i] = v
	}
	return out, nil
}
