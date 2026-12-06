package hashdomain

import (
	"fmt"

	"rosenpass-go/internal/keyedhash"
)

const KeyLen = keyedhash.KeyLen

// EphemeralKEM identifies the ephemeral KEM for protocol-string domain separation.
type EphemeralKEM int

const (
	Kyber512Round3 EphemeralKEM = iota
	MLKEM512
)

func (e EphemeralKEM) ProtocolStringID() string {
	switch e {
	case Kyber512Round3:
		return "Kyber512"
	case MLKEM512:
		return "ML-KEM-512"
	default:
		return ""
	}
}

// Domain is a use-once chaining value.
type Domain struct {
	key  [KeyLen]byte
	kind keyedhash.Kind
}

// Namespace is a reusable domain.
type Namespace struct {
	key  [KeyLen]byte
	kind keyedhash.Kind
}

// Zero returns an all-zero domain.
func Zero(kind keyedhash.Kind) Domain {
	return Domain{kind: kind}
}

// Protocol builds the Rosenpass protocol root domain.
func Protocol(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	s := fmt.Sprintf(
		"Rosenpass v1 mceliece460896 %s ChaChaPoly1305 %s",
		ekem.ProtocolStringID(),
		keyedhash.ProtocolHashID(kind),
	)
	return Zero(kind).Mix([]byte(s))
}

// Mix returns a new domain keyed_hash(key, v).
func (d Domain) Mix(v []byte) (Domain, error) {
	var out [KeyLen]byte
	if err := keyedhash.Hash(d.kind, d.key[:], v, out[:]); err != nil {
		return Domain{}, err
	}
	return Domain{key: out, kind: d.kind}, nil
}

// Dup converts to a reusable namespace.
func (d Domain) Dup() Namespace {
	return Namespace{key: d.key, kind: d.kind}
}

// IntoValue returns the 32-byte chaining value.
func (d Domain) IntoValue() [KeyLen]byte {
	return d.key
}

// Mix on a namespace returns a use-once domain.
func (n Namespace) Mix(v []byte) (Domain, error) {
	var out [KeyLen]byte
	if err := keyedhash.Hash(n.kind, n.key[:], v, out[:]); err != nil {
		return Domain{}, err
	}
	return Domain{key: out, kind: n.kind}, nil
}

// Clear zeroes the namespace key material.
func (n *Namespace) Clear() {
	clear(n.key[:])
}

// Label helpers matching Rust hash_domains.rs.

func Mac(kind keyedhash.Kind, ekem EphemeralKEM) (Namespace, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return Namespace{}, err
	}
	d, err = d.Mix([]byte("mac"))
	if err != nil {
		return Namespace{}, err
	}
	return d.Dup(), nil
}

func Cookie(kind keyedhash.Kind, ekem EphemeralKEM) (Namespace, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return Namespace{}, err
	}
	d, err = d.Mix([]byte("cookie"))
	if err != nil {
		return Namespace{}, err
	}
	return d.Dup(), nil
}

func CookieValue(kind keyedhash.Kind, ekem EphemeralKEM) (Namespace, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return Namespace{}, err
	}
	d, err = d.Mix([]byte("cookie-value"))
	if err != nil {
		return Namespace{}, err
	}
	return d.Dup(), nil
}

func CookieKey(kind keyedhash.Kind, ekem EphemeralKEM) (Namespace, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return Namespace{}, err
	}
	d, err = d.Mix([]byte("cookie-key"))
	if err != nil {
		return Namespace{}, err
	}
	return d.Dup(), nil
}

func PeerID(kind keyedhash.Kind, ekem EphemeralKEM) (Namespace, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return Namespace{}, err
	}
	d, err = d.Mix([]byte("peer id"))
	if err != nil {
		return Namespace{}, err
	}
	return d.Dup(), nil
}

func BiscuitAD(kind keyedhash.Kind, ekem EphemeralKEM) (Namespace, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return Namespace{}, err
	}
	d, err = d.Mix([]byte("biscuit additional data"))
	if err != nil {
		return Namespace{}, err
	}
	return d.Dup(), nil
}

func CKInit(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return Domain{}, err
	}
	return d.Mix([]byte("chaining key init"))
}

func mixExtract(kind keyedhash.Kind, ekem EphemeralKEM, label string) ([KeyLen]byte, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	d, err = d.Mix([]byte("chaining key extract"))
	if err != nil {
		return [KeyLen]byte{}, err
	}
	d, err = d.Mix([]byte(label))
	if err != nil {
		return [KeyLen]byte{}, err
	}
	return d.IntoValue(), nil
}

func MixSeparator(kind keyedhash.Kind, ekem EphemeralKEM) ([KeyLen]byte, error) {
	return mixExtract(kind, ekem, "mix")
}

func HSEnc(kind keyedhash.Kind, ekem EphemeralKEM) ([KeyLen]byte, error) {
	return mixExtract(kind, ekem, "handshake encryption")
}

func IniEnc(kind keyedhash.Kind, ekem EphemeralKEM) ([KeyLen]byte, error) {
	return mixExtract(kind, ekem, "initiator handshake encryption")
}

func ResEnc(kind keyedhash.Kind, ekem EphemeralKEM) ([KeyLen]byte, error) {
	return mixExtract(kind, ekem, "responder handshake encryption")
}

// ExtWireGuardPSKOSK is the default OSK domain separator value.
func ExtWireGuardPSKOSK(kind keyedhash.Kind, ekem EphemeralKEM) ([KeyLen]byte, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	d, err = d.Mix([]byte("chaining key extract"))
	if err != nil {
		return [KeyLen]byte{}, err
	}
	d, err = d.Mix([]byte("user"))
	if err != nil {
		return [KeyLen]byte{}, err
	}
	d, err = d.Mix([]byte("rosenpass.eu"))
	if err != nil {
		return [KeyLen]byte{}, err
	}
	d, err = d.Mix([]byte("wireguard psk"))
	if err != nil {
		return [KeyLen]byte{}, err
	}
	return d.IntoValue(), nil
}
