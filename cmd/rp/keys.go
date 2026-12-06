package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/crypto/curve25519"

	"rosenpass-go/internal/keyfile"
)

// wgPublicKey returns the X25519 public key of a WireGuard secret key.
func wgPublicKey(sk *[keyfile.SymKeyLen]byte) ([keyfile.SymKeyLen]byte, error) {
	var pk [keyfile.SymKeyLen]byte
	out, err := curve25519.X25519(sk[:], curve25519.Basepoint)
	if err != nil {
		return pk, err
	}
	copy(pk[:], out)
	return pk, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// genKey generates a WireGuard secret key (wgsk) and a Rosenpass key pair
// (pqsk, pqpk) in privateKeysDir.
//
// The directory is created with mode 0700 if it does not exist. If it exists,
// it must have mode 0700. Keys that already exist are not overwritten.
func genKey(privateKeysDir string, stderr io.Writer) error {
	if runtime.GOOS == "windows" {
		return fmt.Errorf("Your system %s is not yet supported. We are happy to receive patches to address this :)", runtime.GOOS)
	}

	if info, err := os.Stat(privateKeysDir); err == nil {
		if info.Mode().Perm() != 0o700 {
			return fmt.Errorf("Directory %q has incorrect permissions: please use 0700 for proper security.", privateKeysDir)
		}
	} else if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(privateKeysDir, 0o700); err != nil {
			return err
		}
	} else {
		return err
	}

	wgskPath := filepath.Join(privateKeysDir, "wgsk")
	pqskPath := filepath.Join(privateKeysDir, "pqsk")
	pqpkPath := filepath.Join(privateKeysDir, "pqpk")

	if !exists(wgskPath) {
		wgsk, err := keyfile.RandomSymKey()
		if err != nil {
			return err
		}
		if err := keyfile.StoreSymKeyB64(wgskPath, wgsk); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(stderr, "WireGuard secret key already exists at %q: not regenerating\n", wgskPath)
	}

	if !exists(pqskPath) && !exists(pqpkPath) {
		sk, pk, err := keyfile.GenerateKeypair()
		if err != nil {
			return err
		}
		defer clear(sk)
		if err := keyfile.StorePublicKey(pqpkPath, pk); err != nil {
			return err
		}
		if err := keyfile.StoreSecretKey(pqskPath, sk); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(stderr, "Rosenpass keys already exist in %q: not regenerating\n", privateKeysDir)
	}
	return nil
}

// pubKey creates publicKeysDir (which must not exist) and stores in it the
// WireGuard public key (wgpk, derived from wgsk) and a copy of the Rosenpass
// public key (pqpk) of privateKeysDir.
func pubKey(privateKeysDir, publicKeysDir string) error {
	if exists(publicKeysDir) {
		return fmt.Errorf("Directory %q already exists", publicKeysDir)
	}

	// Read everything first, so that failures do not leave a half-filled
	// public directory behind.
	wgsk, err := keyfile.LoadSymKeyB64(filepath.Join(privateKeysDir, "wgsk"))
	if err != nil {
		return err
	}
	wgpk, err := wgPublicKey(wgsk)
	if err != nil {
		return err
	}
	pqpk, err := os.ReadFile(filepath.Join(privateKeysDir, "pqpk"))
	if err != nil {
		return err
	}

	if err := os.MkdirAll(publicKeysDir, 0o755); err != nil {
		return err
	}
	enc := base64.StdEncoding.EncodeToString(wgpk[:])
	if err := keyfile.WriteFile(filepath.Join(publicKeysDir, "wgpk"), []byte(enc), keyfile.Public); err != nil {
		return err
	}
	return keyfile.WriteFile(filepath.Join(publicKeysDir, "pqpk"), pqpk, keyfile.Public)
}
