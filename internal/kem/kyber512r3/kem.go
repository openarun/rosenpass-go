// Package kyber512r3 wraps Cloudflare CIRCL Kyber512 (NIST Round 3).
package kyber512r3

import (
	"errors"

	"github.com/cloudflare/circl/kem/kyber/kyber512"
)

const (
	PublicKeySize  = kyber512.PublicKeySize
	PrivateKeySize = kyber512.PrivateKeySize
	CiphertextSize = kyber512.CiphertextSize
	SharedKeySize  = kyber512.SharedKeySize
)

var ErrSize = errors.New("kyber512r3: wrong buffer size")

func init() {
	if PublicKeySize != 800 || CiphertextSize != 768 || SharedKeySize != 32 || PrivateKeySize != 1632 {
		panic("kyber512r3: unexpected CIRCL sizes")
	}
}

// GenerateKeyPair writes a new key pair into pk and sk.
func GenerateKeyPair(pk, sk []byte) error {
	if len(pk) != PublicKeySize || len(sk) != PrivateKeySize {
		return ErrSize
	}
	scheme := kyber512.Scheme()
	pub, priv, err := scheme.GenerateKeyPair()
	if err != nil {
		return err
	}
	pb, err := pub.MarshalBinary()
	if err != nil {
		return err
	}
	sb, err := priv.MarshalBinary()
	if err != nil {
		return err
	}
	copy(pk, pb)
	copy(sk, sb)
	clear(sb)
	return nil
}

// Encapsulate writes ciphertext and shared secret for public key pk.
func Encapsulate(ct, ss, pk []byte) error {
	if len(ct) != CiphertextSize || len(ss) != SharedKeySize || len(pk) != PublicKeySize {
		return ErrSize
	}
	scheme := kyber512.Scheme()
	pub, err := scheme.UnmarshalBinaryPublicKey(pk)
	if err != nil {
		return err
	}
	ctOut, ssOut, err := scheme.Encapsulate(pub)
	if err != nil {
		return err
	}
	copy(ct, ctOut)
	copy(ss, ssOut)
	clear(ssOut)
	return nil
}

// Decapsulate recovers shared secret from ciphertext using sk.
func Decapsulate(ss, ct, sk []byte) error {
	if len(ss) != SharedKeySize || len(ct) != CiphertextSize || len(sk) != PrivateKeySize {
		return ErrSize
	}
	scheme := kyber512.Scheme()
	priv, err := scheme.UnmarshalBinaryPrivateKey(sk)
	if err != nil {
		return err
	}
	ssOut, err := scheme.Decapsulate(priv, ct)
	if err != nil {
		return err
	}
	copy(ss, ssOut)
	clear(ssOut)
	return nil
}
