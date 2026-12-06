package keyedhash

import "errors"

var errLen = errors.New("keyedhash: wrong key or output length")

// Kind selects the protocol keyed-hash primitive.
type Kind int

const (
	IncorrectHmacBlake2bKind Kind = iota
	KeyedShake256Kind
)

// Hash applies the selected keyed hash.
func Hash(kind Kind, key, data, out []byte) error {
	switch kind {
	case IncorrectHmacBlake2bKind:
		return IncorrectHmacBlake2b(key, data, out)
	case KeyedShake256Kind:
		return KeyedShake256(key, data, out)
	default:
		return errors.New("keyedhash: unknown kind")
	}
}

// ProtocolHashID returns the hash id substring used in the protocol string.
func ProtocolHashID(kind Kind) string {
	switch kind {
	case IncorrectHmacBlake2bKind:
		return "BLAKE2s" // intentional misnomer; matches Rust wire string
	case KeyedShake256Kind:
		return "SHAKE256"
	default:
		return ""
	}
}
