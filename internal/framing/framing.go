// Package framing implements the length-prefix encoding used on the Rosenpass
// API socket and on the PSK broker socket: every message is preceded by its
// length as an unsigned 64 bit little-endian integer.
//
// This matches rosenpass-rs' util::length_prefix_encoding.
package framing

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// HeaderSize is the size of the length prefix.
const HeaderSize = 8

// ErrTooLarge is returned by Read when the announced message length exceeds
// the permitted maximum.
var ErrTooLarge = errors.New("message does not fit in the buffer")

// Encode returns the length prefix followed by payload.
func Encode(payload []byte) []byte {
	out := make([]byte, HeaderSize+len(payload))
	binary.LittleEndian.PutUint64(out, uint64(len(payload)))
	copy(out[HeaderSize:], payload)
	return out
}

// Write writes payload with its length prefix, in a single Write call so that
// ancillary data attached by a wrapping writer lands on the first byte.
func Write(w io.Writer, payload []byte) error {
	_, err := w.Write(Encode(payload))
	return err
}

// Read reads one message of at most max bytes. A clean end of stream before
// the first header byte is reported as io.EOF.
func Read(r io.Reader, max int) ([]byte, error) {
	var hdr [HeaderSize]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err // io.EOF only if nothing was read
	}
	n := binary.LittleEndian.Uint64(hdr[:])
	if n > uint64(max) {
		return nil, fmt.Errorf("%w: %d > %d bytes", ErrTooLarge, n, max)
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return buf, nil
}
