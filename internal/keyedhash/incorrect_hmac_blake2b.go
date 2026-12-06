package keyedhash

import (
	"golang.org/x/crypto/blake2b"
)

const (
	KeyLen  = 32
	HashLen = 32
)

// IncorrectHmacBlake2b is the intentional Rosenpass V02 keyed hash
// (see rosenpass issue #68): HMAC-shaped construction over Blake2b-MAC-256
// that only accepts 32-byte keys.
func IncorrectHmacBlake2b(key, data, out []byte) error {
	if len(key) != KeyLen || len(out) != HashLen {
		return errLen
	}
	var ipad, opad, tmpKey, outer [KeyLen]byte
	defer clear(tmpKey[:])
	defer clear(outer[:])
	defer clear(ipad[:])
	defer clear(opad[:])
	for i := 0; i < KeyLen; i++ {
		ipad[i] = 0x36
		opad[i] = 0x5c
	}
	copy(tmpKey[:], key)
	for i := 0; i < KeyLen; i++ {
		tmpKey[i] ^= ipad[i]
	}
	if err := blake2bMAC(tmpKey[:], data, outer[:]); err != nil {
		return err
	}
	copy(tmpKey[:], key)
	for i := 0; i < KeyLen; i++ {
		tmpKey[i] ^= opad[i]
	}
	return blake2bMAC(tmpKey[:], outer[:], out)
}

func blake2bMAC(key, data, out []byte) error {
	h, err := blake2b.New256(key)
	if err != nil {
		return err
	}
	_, _ = h.Write(data)
	sum := h.Sum(nil)
	copy(out, sum)
	clear(sum)
	return nil
}
