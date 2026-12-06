package mceliece460896r3_test

import (
	"bytes"
	"testing"

	"rosenpass-go/internal/kem/mceliece460896r3"
)

func TestSizes(t *testing.T) {
	if mceliece460896r3.PublicKeySize != 524160 {
		t.Fatalf("pk size %d", mceliece460896r3.PublicKeySize)
	}
	if mceliece460896r3.PrivateKeySize != 13568 {
		t.Fatalf("sk size %d", mceliece460896r3.PrivateKeySize)
	}
	if mceliece460896r3.CiphertextSize != 188 {
		t.Fatalf("ct size %d", mceliece460896r3.CiphertextSize)
	}
}

func TestRoundTrip(t *testing.T) {
	pk := make([]byte, mceliece460896r3.PublicKeySize)
	sk := make([]byte, mceliece460896r3.PrivateKeySize)
	if err := mceliece460896r3.GenerateKeyPair(pk, sk); err != nil {
		t.Fatal(err)
	}
	ct := make([]byte, mceliece460896r3.CiphertextSize)
	ss1 := make([]byte, mceliece460896r3.SharedKeySize)
	if err := mceliece460896r3.Encapsulate(ct, ss1, pk); err != nil {
		t.Fatal(err)
	}
	ss2 := make([]byte, mceliece460896r3.SharedKeySize)
	if err := mceliece460896r3.Decapsulate(ss2, ct, sk); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ss1, ss2) {
		t.Fatal("shared secrets differ")
	}
}
