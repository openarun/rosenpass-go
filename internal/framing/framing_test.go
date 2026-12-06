package framing

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestEncodeBytes(t *testing.T) {
	got := Encode([]byte{0xAA, 0xBB, 0xCC})
	want := []byte{3, 0, 0, 0, 0, 0, 0, 0, 0xAA, 0xBB, 0xCC}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x want %x", got, want)
	}
	// u64 little endian: 0x0102 -> 02 01 00 ...
	big := Encode(make([]byte, 0x102))
	if !bytes.Equal(big[:8], []byte{0x02, 0x01, 0, 0, 0, 0, 0, 0}) {
		t.Fatalf("header %x", big[:8])
	}
}

func TestReadWriteRoundTrip(t *testing.T) {
	var b bytes.Buffer
	for _, m := range [][]byte{{}, {1}, bytes.Repeat([]byte{7}, 300)} {
		if err := Write(&b, m); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range [][]byte{{}, {1}, bytes.Repeat([]byte{7}, 300)} {
		got, err := Read(&b, 4096)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("got %x err %v want %x", got, err, want)
		}
	}
	if _, err := Read(&b, 4096); err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestReadErrors(t *testing.T) {
	if _, err := Read(bytes.NewReader(Encode(make([]byte, 100))), 99); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
	// Absurd length must not allocate.
	huge := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	if _, err := Read(bytes.NewReader(huge), 4096); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
	if _, err := Read(bytes.NewReader(Encode([]byte{1, 2, 3})[:10]), 4096); err != io.ErrUnexpectedEOF {
		t.Fatalf("truncated body: %v", err)
	}
	if _, err := Read(bytes.NewReader([]byte{1, 0, 0}), 4096); err != io.ErrUnexpectedEOF {
		t.Fatalf("truncated header: %v", err)
	}
}
