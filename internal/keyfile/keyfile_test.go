package keyfile

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGenerateAndLoadKeypair(t *testing.T) {
	dir := t.TempDir()
	sk, pk := filepath.Join(dir, "sk"), filepath.Join(dir, "pk")
	if err := GenerateAndSaveKeypair(sk, pk); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		for path, mode := range map[string]os.FileMode{sk: 0o600, pk: 0o644} {
			st, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			// umask can only remove bits.
			if got := st.Mode().Perm(); got&^mode != 0 || (path == sk && got != 0o600) {
				t.Errorf("%s mode = %o, want %o", filepath.Base(path), got, mode)
			}
		}
	}
	skData, err := LoadSecretKey(sk)
	if err != nil || len(skData) != SecretKeyLen {
		t.Fatalf("LoadSecretKey: %d bytes, %v", len(skData), err)
	}
	pkData, err := LoadPublicKey(pk)
	if err != nil || len(pkData) != PublicKeyLen {
		t.Fatalf("LoadPublicKey: %d bytes, %v", len(pkData), err)
	}
	// Loading with the wrong kind fails: sizes differ.
	if _, err := LoadPublicKey(sk); err == nil {
		t.Fatal("secret key loaded as public key")
	}
	if _, err := LoadSecretKey(pk); err == nil {
		t.Fatal("public key loaded as secret key (file too long)")
	}
}

func TestSymKeyB64RoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "k")
	key, err := RandomSymKey()
	if err != nil {
		t.Fatal(err)
	}
	if err := StoreSymKeyB64(path, key); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if len(raw) != 44 || string(raw) != base64.StdEncoding.EncodeToString(key[:]) {
		t.Fatalf("file content %q is not plain base64 without newline", raw)
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
			t.Errorf("mode = %o, want 600", st.Mode().Perm())
		}
	}
	got, err := LoadSymKeyB64(path)
	if err != nil || !bytes.Equal(got[:], key[:]) {
		t.Fatalf("round trip: %v", err)
	}
}

func TestLoadSymKeyB64Errors(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"garbage":  "!!!not base64!!!",
		"short":    base64.StdEncoding.EncodeToString(make([]byte, 16)),
		"long":     base64.StdEncoding.EncodeToString(make([]byte, 48)),
		"toolarge": string(bytes.Repeat([]byte("A"), MaxB64FileSize+1)),
	} {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(content), 0o600)
		if _, err := LoadSymKeyB64(p); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	// A trailing newline (as written by `wg genpsk`) is accepted.
	p := filepath.Join(dir, "nl")
	os.WriteFile(p, []byte(base64.StdEncoding.EncodeToString(make([]byte, 32))+"\n"), 0o600)
	if _, err := LoadSymKeyB64(p); err != nil {
		t.Errorf("trailing newline: %v", err)
	}
}

func TestWriteFileForcesMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permission bits")
	}
	path := filepath.Join(t.TempDir(), "k")
	if err := os.WriteFile(path, []byte("old"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o666); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, []byte("new"), Secret); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 600", st.Mode().Perm())
	}
}

func TestLoadSecretRejectsLooseMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permission bits")
	}
	dir := t.TempDir()
	sk, pk := filepath.Join(dir, "sk"), filepath.Join(dir, "pk")
	if err := GenerateAndSaveKeypair(sk, pk); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sk, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSecretKey(sk); err == nil {
		t.Fatal("world-readable secret key accepted")
	}
	psk := filepath.Join(dir, "psk")
	key, err := RandomSymKey()
	if err != nil {
		t.Fatal(err)
	}
	if err := StoreSymKeyB64(psk, key); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(psk, 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSymKeyB64(psk); err == nil {
		t.Fatal("group-readable PSK accepted")
	}
}

func TestWriteFileRejectsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix O_NOFOLLOW")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("victim"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(link, []byte("pwn"), Secret); err == nil {
		t.Fatal("symlink write accepted")
	}
	raw, _ := os.ReadFile(target)
	if string(raw) != "victim" {
		t.Fatalf("symlink target mutated: %q", raw)
	}
}
