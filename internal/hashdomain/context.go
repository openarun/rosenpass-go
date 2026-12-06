package hashdomain

import "rosenpass-go/internal/keyedhash"

// NamespaceFromValue builds a reusable namespace from a raw 32-byte chaining
// value. It is the counterpart of Rust's SecretHashDomain::danger_from_secret
// followed by dup(); callers must only pass values that were produced by this
// protocol (for example, a chaining key recovered from a decrypted biscuit).
func NamespaceFromValue(kind keyedhash.Kind, key [KeyLen]byte) Namespace {
	return Namespace{key: key, kind: kind}
}

// Value returns the 32-byte chaining value stored in the namespace.
func (n Namespace) Value() [KeyLen]byte {
	return n.key
}

// Kind returns the keyed hash primitive this namespace is bound to.
func (n Namespace) Kind() keyedhash.Kind {
	return n.kind
}

// MixMany mixes every value in order, as Rust's HashDomain::mix_many.
func (d Domain) MixMany(vs ...[]byte) (Domain, error) {
	var err error
	for _, v := range vs {
		d, err = d.Mix(v)
		if err != nil {
			return Domain{}, err
		}
	}
	return d, nil
}

// chain derives protocol/label0/label1/... as a use-once domain.
func chain(kind keyedhash.Kind, ekem EphemeralKEM, labels ...string) (Domain, error) {
	d, err := Protocol(kind, ekem)
	if err != nil {
		return Domain{}, err
	}
	for _, l := range labels {
		d, err = d.Mix([]byte(l))
		if err != nil {
			return Domain{}, err
		}
	}
	return d, nil
}

// CKEUser is the "chaining key extract" / "user" domain used as the root of
// custom OSK domain separators.
func CKEUser(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	return chain(kind, ekem, "chaining key extract", "user")
}

// Protocol context domains (protocol_context.rs).

func ProtocolContextOutput(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	return chain(kind, ekem, "context", "protocol context", "output")
}

func ProtocolContextCommon(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	return chain(kind, ekem, "context", "protocol context", "common")
}

func ProtocolContextInitiator(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	return chain(kind, ekem, "context", "protocol context", "initiator")
}

func ProtocolContextResponder(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	return chain(kind, ekem, "context", "protocol context", "responder")
}

// Additional data domains (user supplied data bound into the protocol context).

func AdditionalDataUserCommon(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	return chain(kind, ekem, "context", "additional data", "user", "common")
}

func AdditionalDataUserInitiator(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	return chain(kind, ekem, "context", "additional data", "user", "initiator")
}

func AdditionalDataUserResponder(kind keyedhash.Kind, ekem EphemeralKEM) (Domain, error) {
	return chain(kind, ekem, "context", "additional data", "user", "responder")
}
