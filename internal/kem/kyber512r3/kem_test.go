package kyber512r3_test

import (
	"bytes"
	"testing"

	"rosenpass-go/internal/kem/kyber512r3"
)

func TestRoundTrip(t *testing.T) {
	pk := make([]byte, kyber512r3.PublicKeySize)
	sk := make([]byte, kyber512r3.PrivateKeySize)
	if err := kyber512r3.GenerateKeyPair(pk, sk); err != nil {
		t.Fatal(err)
	}
	ct := make([]byte, kyber512r3.CiphertextSize)
	ss1 := make([]byte, kyber512r3.SharedKeySize)
	if err := kyber512r3.Encapsulate(ct, ss1, pk); err != nil {
		t.Fatal(err)
	}
	ss2 := make([]byte, kyber512r3.SharedKeySize)
	if err := kyber512r3.Decapsulate(ss2, ct, sk); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ss1, ss2) {
		t.Fatal("shared secrets differ")
	}
}
