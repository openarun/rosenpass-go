package keyedhash

import (
	"golang.org/x/crypto/sha3"
)

// KeyedShake256 implements Rosenpass V03 keyed hash: SHAKE256(key || data)
// truncated to 32 bytes.
func KeyedShake256(key, data, out []byte) error {
	if len(key) != KeyLen || len(out) != HashLen {
		return errLen
	}
	h := sha3.NewShake256()
	_, _ = h.Write(key)
	_, _ = h.Write(data)
	_, err := h.Read(out)
	return err
}
