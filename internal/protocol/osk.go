package protocol

import (
	"fmt"

	"rosenpass-go/internal/hashdomain"
)

// OskDomainSeparator binds the output shared key (OSK) to its purpose.
// The zero value is the default WireGuard PSK separator.
type OskDomainSeparator struct {
	custom    bool
	namespace []byte
	labels    [][]byte
}

// WireGuardPSKSeparator is the default separator
// ("rosenpass.eu" / "wireguard psk").
func WireGuardPSKSeparator() OskDomainSeparator { return OskDomainSeparator{} }

// CustomOSKSeparator builds a custom separator from a namespace and labels.
func CustomOSKSeparator(namespace string, labels ...string) OskDomainSeparator {
	sep := OskDomainSeparator{custom: true, namespace: []byte(namespace)}
	for _, l := range labels {
		sep.labels = append(sep.labels, []byte(l))
	}
	return sep
}

// compress derives the 32-byte value mixed into the session chaining key.
func (o OskDomainSeparator) compress(v Version) ([KeyLen]byte, error) {
	kind, ekem := v.KeyedHash(), v.EphemeralKEM()
	if !o.custom {
		return hashdomain.ExtWireGuardPSKOSK(kind, ekem)
	}
	d, err := hashdomain.CKEUser(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	if d, err = d.Mix(o.namespace); err != nil {
		return [KeyLen]byte{}, err
	}
	if d, err = d.MixMany(o.labels...); err != nil {
		return [KeyLen]byte{}, err
	}
	return d.IntoValue(), nil
}

// OSK returns the shared key established with peer, using the peer's
// configured domain separator. It fails if there is no session.
func (s *CryptoServer) OSK(peer PeerPtr) ([KeyLen]byte, error) {
	p := s.peers[peer]
	return s.OSKWithDomainSeparator(peer, p.OSKDomainSeparator)
}

// OSKWithDomainSeparator is like OSK with an explicit domain separator.
func (s *CryptoServer) OSKWithDomainSeparator(peer PeerPtr, sep OskDomainSeparator) ([KeyLen]byte, error) {
	p := s.peers[peer]
	if p.Session == nil {
		return [KeyLen]byte{}, fmt.Errorf("%w %d", ErrNoSession, peer)
	}
	compressed, err := sep.compress(p.Version)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	d, err := p.Session.CK.Mix(compressed[:])
	if err != nil {
		return [KeyLen]byte{}, err
	}
	return d.IntoValue(), nil
}
