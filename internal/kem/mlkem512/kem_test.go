package mlkem512_test

import (
	"bytes"
	"testing"

	"rosenpass-go/internal/kem/mlkem512"
)

func TestRoundTrip(t *testing.T) {
	pk := make([]byte, mlkem512.PublicKeySize)
	sk := make([]byte, mlkem512.PrivateKeySize)
	if err := mlkem512.GenerateKeyPair(pk, sk); err != nil {
		t.Fatal(err)
	}
	ct := make([]byte, mlkem512.CiphertextSize)
	ss1 := make([]byte, mlkem512.SharedKeySize)
	if err := mlkem512.Encapsulate(ct, ss1, pk); err != nil {
		t.Fatal(err)
	}
	ss2 := make([]byte, mlkem512.SharedKeySize)
	if err := mlkem512.Decapsulate(ss2, ct, sk); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ss1, ss2) {
		t.Fatal("shared secrets differ")
	}
}
