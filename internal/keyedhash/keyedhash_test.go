package keyedhash_test

import (
	"bytes"
	"testing"

	"rosenpass-go/internal/keyedhash"
)

func TestIncorrectHmacBlake2bVector(t *testing.T) {
	key := make([]byte, 32)
	data := bytes.Repeat([]byte{255}, 32)
	out := make([]byte, 32)
	if err := keyedhash.IncorrectHmacBlake2b(key, data, out); err != nil {
		t.Fatal(err)
	}
	want := []byte{
		5, 152, 135, 141, 151, 106, 147, 8, 220, 95, 38, 66, 29, 33, 3,
		104, 250, 114, 131, 119, 27, 56, 59, 44, 11, 67, 230, 113, 112, 20, 80, 103,
	}
	if !bytes.Equal(out, want) {
		t.Fatalf("got %v want %v", out, want)
	}
}

func TestKeyedShake256Vector(t *testing.T) {
	key := make([]byte, 32)
	data := bytes.Repeat([]byte{255}, 32)
	out := make([]byte, 32)
	if err := keyedhash.KeyedShake256(key, data, out); err != nil {
		t.Fatal(err)
	}
	want := []byte{
		174, 4, 47, 188, 1, 228, 179, 246, 67, 43, 255, 94, 155, 11,
		187, 161, 38, 110, 217, 23, 4, 62, 172, 30, 218, 187, 249, 80, 171, 21, 145, 238,
	}
	if !bytes.Equal(out, want) {
		t.Fatalf("got %v want %v", out, want)
	}
}
