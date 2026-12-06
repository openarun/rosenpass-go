// Package mceliece460896r3 implements Classic McEliece 460896 NIST Round 3
// (SK 13568, PK 524160, CT 188) in pure Go (ccgo-transpiled PQClean Round 3).
//
// Rebuild platform stubs with: go generate ./internal/kem/mceliece460896r3
package mceliece460896r3

import (
	"errors"
	"unsafe"

	"modernc.org/libc"
)

const (
	PublicKeySize  = 524160
	PrivateKeySize = 13568
	CiphertextSize = 188
	SharedKeySize  = 32
)

var (
	ErrKeygen = errors.New("mceliece460896r3: keygen failed")
	ErrEncaps = errors.New("mceliece460896r3: encaps failed")
	ErrDecaps = errors.New("mceliece460896r3: decaps failed")
	ErrSize   = errors.New("mceliece460896r3: wrong buffer size")
)

func allocCopy(tls *libc.TLS, b []byte) (uintptr, error) {
	p := libc.Xmalloc(tls, libc.Tsize_t(len(b)))
	if p == 0 {
		return 0, errors.New("mceliece460896r3: out of memory")
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(p)), len(b)), b)
	return p, nil
}

func allocZero(tls *libc.TLS, n int) (uintptr, error) {
	p := libc.Xcalloc(tls, 1, libc.Tsize_t(n))
	if p == 0 {
		return 0, errors.New("mceliece460896r3: out of memory")
	}
	return p, nil
}

// freeC zeroes n bytes at p, then frees it. The buffers hold secret keys and
// shared secrets, which must not linger in freed C heap memory.
func freeC(tls *libc.TLS, p uintptr, n int) {
	clear(unsafe.Slice((*byte)(unsafe.Pointer(p)), n))
	libc.Xfree(tls, p)
}

func copyOut(dst []byte, p uintptr) {
	copy(dst, unsafe.Slice((*byte)(unsafe.Pointer(p)), len(dst)))
}

// GenerateKeyPair writes a new key pair into pk and sk.
func GenerateKeyPair(pk, sk []byte) error {
	if len(pk) != PublicKeySize || len(sk) != PrivateKeySize {
		return ErrSize
	}
	tls := libc.NewTLS()
	defer tls.Close()
	ppk, err := allocZero(tls, PublicKeySize)
	if err != nil {
		return err
	}
	defer freeC(tls, ppk, PublicKeySize)
	psk, err := allocZero(tls, PrivateKeySize)
	if err != nil {
		return err
	}
	defer freeC(tls, psk, PrivateKeySize)
	if rc := PQCLEAN_MCELIECE460896_VEC_crypto_kem_keypair(tls, ppk, psk); rc != 0 {
		return ErrKeygen
	}
	copyOut(pk, ppk)
	copyOut(sk, psk)
	return nil
}

// Encapsulate writes ciphertext and shared secret for public key pk.
func Encapsulate(ct, ss, pk []byte) error {
	if len(ct) != CiphertextSize || len(ss) != SharedKeySize || len(pk) != PublicKeySize {
		return ErrSize
	}
	tls := libc.NewTLS()
	defer tls.Close()
	ppk, err := allocCopy(tls, pk)
	if err != nil {
		return err
	}
	defer freeC(tls, ppk, PublicKeySize)
	pct, err := allocZero(tls, CiphertextSize)
	if err != nil {
		return err
	}
	defer freeC(tls, pct, CiphertextSize)
	pss, err := allocZero(tls, SharedKeySize)
	if err != nil {
		return err
	}
	defer freeC(tls, pss, SharedKeySize)
	if rc := PQCLEAN_MCELIECE460896_VEC_crypto_kem_enc(tls, pct, pss, ppk); rc != 0 {
		return ErrEncaps
	}
	copyOut(ct, pct)
	copyOut(ss, pss)
	return nil
}

// Decapsulate recovers shared secret from ciphertext using sk.
func Decapsulate(ss, ct, sk []byte) error {
	if len(ss) != SharedKeySize || len(ct) != CiphertextSize || len(sk) != PrivateKeySize {
		return ErrSize
	}
	tls := libc.NewTLS()
	defer tls.Close()
	psk, err := allocCopy(tls, sk)
	if err != nil {
		return err
	}
	defer freeC(tls, psk, PrivateKeySize)
	pct, err := allocCopy(tls, ct)
	if err != nil {
		return err
	}
	defer freeC(tls, pct, CiphertextSize)
	pss, err := allocZero(tls, SharedKeySize)
	if err != nil {
		return err
	}
	defer freeC(tls, pss, SharedKeySize)
	if rc := PQCLEAN_MCELIECE460896_VEC_crypto_kem_dec(tls, pss, pct, psk); rc != 0 {
		return ErrDecaps
	}
	copyOut(ss, pss)
	return nil
}
