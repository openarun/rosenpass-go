// Package keyfile reads and writes Rosenpass key files.
//
// Static keys (Classic McEliece 460896 Round 3) are stored as raw binary:
// the secret key with mode 0600, the public key with mode 0644. Symmetric
// keys (pre-shared keys, output keys) are stored as base64 (standard
// alphabet, with padding, no trailing newline).
package keyfile

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"rosenpass-go/internal/kem/mceliece460896r3"
)

const (
	// PublicKeyLen is the size of a static public key file.
	PublicKeyLen = mceliece460896r3.PublicKeySize
	// SecretKeyLen is the size of a static secret key file.
	SecretKeyLen = mceliece460896r3.PrivateKeySize
	// SymKeyLen is the size of a symmetric key (pre-shared key, OSK).
	SymKeyLen = 32

	// MaxB64FileSize bounds the size of base64 key files read.
	MaxB64FileSize = 1000
)

// Visibility selects the file mode of written files.
type Visibility int

const (
	// Public files get mode 0644.
	Public Visibility = iota
	// Secret files get mode 0600.
	Secret
)

func (v Visibility) mode() os.FileMode {
	if v == Secret {
		return 0o600
	}
	return 0o644
}

// WriteFile creates or truncates path and writes data. The mode is forced
// with chmod after opening, so overwriting an existing file with a wider mode
// (for example a world-readable secret key) tightens it. On Unix the open
// uses O_NOFOLLOW so a symlink at path is refused.
func WriteFile(path string, data []byte, v Visibility) error {
	f, err := openWrite(path, v.mode())
	if err != nil {
		return err
	}
	if err := f.Chmod(v.mode()); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// readExact reads the whole file, which must be exactly size bytes long.
func readExact(path string, size int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, size)
	if _, err := io.ReadFull(f, buf); err != nil {
		return nil, fmt.Errorf("could not load file %q: %w", path, err)
	}
	var dummy [8]byte
	if n, _ := f.Read(dummy[:]); n != 0 {
		return nil, fmt.Errorf("could not load file %q: file too long", path)
	}
	return buf, nil
}

// LoadPublicKey loads a static public key.
func LoadPublicKey(path string) ([]byte, error) { return readExact(path, PublicKeyLen) }

// LoadSecretKey loads a static secret key. On Unix it refuses symlinks and
// files that are group- or world-accessible.
func LoadSecretKey(path string) ([]byte, error) {
	if err := checkSecretFileMode(path); err != nil {
		return nil, err
	}
	return readExact(path, SecretKeyLen)
}

// StorePublicKey writes a static public key with mode 0644.
func StorePublicKey(path string, pk []byte) error { return WriteFile(path, pk, Public) }

// StoreSecretKey writes a static secret key with mode 0600.
func StoreSecretKey(path string, sk []byte) error { return WriteFile(path, sk, Secret) }

// GenerateKeypair creates a new static key pair.
func GenerateKeypair() (sk, pk []byte, err error) {
	sk = make([]byte, SecretKeyLen)
	pk = make([]byte, PublicKeyLen)
	if err := mceliece460896r3.GenerateKeyPair(pk, sk); err != nil {
		return nil, nil, err
	}
	return sk, pk, nil
}

// GenerateAndSaveKeypair generates a static key pair and stores it.
func GenerateAndSaveKeypair(secretKeyPath, publicKeyPath string) error {
	sk, pk, err := GenerateKeypair()
	if err != nil {
		return err
	}
	defer clear(sk)
	if err := StoreSecretKey(secretKeyPath, sk); err != nil {
		return err
	}
	return StorePublicKey(publicKeyPath, pk)
}

// LoadSymKeyB64 loads a base64-encoded 32-byte key (e.g. a pre-shared key).
// On Unix it refuses symlinks and files that are group- or world-accessible.
func LoadSymKeyB64(path string) (*[SymKeyLen]byte, error) {
	if err := checkSecretFileMode(path); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	defer clear(data)
	if len(data) > MaxB64FileSize {
		return nil, fmt.Errorf("could not load file %q: file too long", path)
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(strings.TrimRight(string(data), "\r\n"))
	if err != nil {
		return nil, fmt.Errorf("could not decode base64 file %q: %w", path, err)
	}
	defer clear(raw)
	if len(raw) != SymKeyLen {
		return nil, fmt.Errorf("could not decode base64 file %q: key has %d bytes, expected %d", path, len(raw), SymKeyLen)
	}
	var key [SymKeyLen]byte
	copy(key[:], raw)
	return &key, nil
}

// StoreSymKeyB64 writes a 32-byte key as base64 with mode 0600.
func StoreSymKeyB64(path string, key *[SymKeyLen]byte) error {
	enc := make([]byte, base64.StdEncoding.EncodedLen(SymKeyLen))
	base64.StdEncoding.Encode(enc, key[:])
	err := WriteFile(path, enc, Secret)
	clear(enc)
	return err
}

// RandomSymKey returns a fresh random 32-byte key.
func RandomSymKey() (*[SymKeyLen]byte, error) {
	var k [SymKeyLen]byte
	if _, err := rand.Read(k[:]); err != nil {
		return nil, errors.New("could not read random bytes: " + err.Error())
	}
	return &k, nil
}
