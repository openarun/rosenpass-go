// Package mlkem512 wraps Cloudflare CIRCL ML-KEM-512 (FIPS 203) for Rosenpass V03.
package mlkem512

import (
	"errors"

	circl "github.com/cloudflare/circl/kem/mlkem/mlkem512"
)

const (
	PublicKeySize  = circl.PublicKeySize
	PrivateKeySize = circl.PrivateKeySize
	CiphertextSize = circl.CiphertextSize
	SharedKeySize  = circl.SharedKeySize
)

var ErrSize = errors.New("mlkem512: wrong buffer size")

func init() {
	if PublicKeySize != 800 || CiphertextSize != 768 || SharedKeySize != 32 {
		panic("mlkem512: unexpected sizes")
	}
}

// GenerateKeyPair writes a new ML-KEM-512 key pair.
func GenerateKeyPair(pk, sk []byte) error {
	if len(pk) != PublicKeySize || len(sk) != PrivateKeySize {
		return ErrSize
	}
	scheme := circl.Scheme()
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

// Encapsulate performs ML-KEM-512 encapsulation.
func Encapsulate(ct, ss, pk []byte) error {
	if len(ct) != CiphertextSize || len(ss) != SharedKeySize || len(pk) != PublicKeySize {
		return ErrSize
	}
	scheme := circl.Scheme()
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

// Decapsulate performs ML-KEM-512 decapsulation.
func Decapsulate(ss, ct, sk []byte) error {
	if len(ss) != SharedKeySize || len(ct) != CiphertextSize || len(sk) != PrivateKeySize {
		return ErrSize
	}
	scheme := circl.Scheme()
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
