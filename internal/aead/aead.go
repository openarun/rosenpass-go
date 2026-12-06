package aead

import (
	"errors"

	"golang.org/x/crypto/chacha20poly1305"
)

const (
	KeyLen   = 32
	NonceLen = 12
	TagLen   = 16
	XNonceLen = 24
)

var (
	ErrKey    = errors.New("aead: bad key length")
	ErrNonce  = errors.New("aead: bad nonce length")
	ErrOpen   = errors.New("aead: authentication failed")
)

// Encrypt ChaCha20-Poly1305 IETF. dst must have room for len(plaintext)+TagLen.
// Nonce is 12 bytes (all-zero used during handshake encrypt_and_mix).
func Encrypt(key, nonce, ad, plaintext, dst []byte) ([]byte, error) {
	if len(key) != KeyLen {
		return nil, ErrKey
	}
	if len(nonce) != NonceLen {
		return nil, ErrNonce
	}
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}
	return aead.Seal(dst[:0], nonce, plaintext, ad), nil
}

// Decrypt ChaCha20-Poly1305 IETF.
func Decrypt(key, nonce, ad, ciphertext, dst []byte) ([]byte, error) {
	if len(key) != KeyLen {
		return nil, ErrKey
	}
	if len(nonce) != NonceLen {
		return nil, ErrNonce
	}
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}
	out, err := aead.Open(dst[:0], nonce, ciphertext, ad)
	if err != nil {
		return nil, ErrOpen
	}
	return out, nil
}

// EncryptX XChaCha20-Poly1305 (biscuit / cookie). Nonce is 24 bytes.
func EncryptX(key, nonce, ad, plaintext, dst []byte) ([]byte, error) {
	if len(key) != KeyLen {
		return nil, ErrKey
	}
	if len(nonce) != XNonceLen {
		return nil, ErrNonce
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	return aead.Seal(dst[:0], nonce, plaintext, ad), nil
}

// DecryptX XChaCha20-Poly1305.
func DecryptX(key, nonce, ad, ciphertext, dst []byte) ([]byte, error) {
	if len(key) != KeyLen {
		return nil, ErrKey
	}
	if len(nonce) != XNonceLen {
		return nil, ErrNonce
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	out, err := aead.Open(dst[:0], nonce, ciphertext, ad)
	if err != nil {
		return nil, ErrOpen
	}
	return out, nil
}
