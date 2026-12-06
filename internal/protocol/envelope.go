package protocol

import (
	"crypto/rand"
	"crypto/subtle"

	"rosenpass-go/internal/msgs"
)

const (
	cookieValueLen = msgs.MACSize
)

// sealEnvelope computes the envelope MAC for a message addressed to peer
// (keyed by the peer's static public key) and fills in the cookie field.
// The message type must already be set.
func (s *CryptoServer) sealEnvelope(peer PeerPtr, e msgs.Envelope) error {
	p := s.peers[peer]
	su, err := suiteFor(p.Version)
	if err != nil {
		return err
	}
	d, err := su.mac.Mix(p.SPKT)
	if err != nil {
		return err
	}
	d, err = d.Mix(e.BytesBeforeMAC())
	if err != nil {
		return err
	}
	v := d.IntoValue()
	copy(e.MAC(), v[:msgs.MACSize])
	return s.sealCookie(peer, e)
}

// sealCookie fills the cookie field if the peer has an ongoing initiator
// handshake, which is the only state that carries a cookie value. The value
// is the one received in a CookieReply while it is fresh (PeerCookieValueEpoch),
// and random otherwise. The cookie mechanism is experimental and always uses
// SHAKE256 with the Kyber512 domain, regardless of the peer's version.
func (s *CryptoServer) sealCookie(peer PeerPtr, e msgs.Envelope) error {
	hs := s.peers[peer].Handshake
	if hs == nil {
		return nil
	}
	if hs.cookieSet && hasHappened(hs.cookieSetAt+PeerCookieValueEpoch-s.Now(), 0) {
		// Stale: forget the received value.
		hs.cookieSet = false
		if _, err := rand.Read(hs.cookieValue[:]); err != nil {
			return err
		}
	}
	doms, err := cookieDomains()
	if err != nil {
		return err
	}
	d, err := doms.cookie.Mix(hs.cookieValue[:])
	if err != nil {
		return err
	}
	d, err = d.Mix(e.Buf[:len(e.Buf)-msgs.CookieSize])
	if err != nil {
		return err
	}
	v := d.IntoValue()
	copy(e.Cookie(), v[:msgs.CookieSize])
	return nil
}

// checkSeal verifies the envelope MAC, which is keyed by our own static
// public key, under the given protocol version.
func (s *CryptoServer) checkSeal(e msgs.Envelope, v Version) (bool, error) {
	su, err := suiteFor(v)
	if err != nil {
		return false, err
	}
	d, err := su.mac.Mix(s.SPKM)
	if err != nil {
		return false, err
	}
	d, err = d.Mix(e.BytesBeforeMAC())
	if err != nil {
		return false, err
	}
	expected := d.IntoValue()
	return subtle.ConstantTimeCompare(e.MAC(), expected[:msgs.MACSize]) == 1, nil
}
