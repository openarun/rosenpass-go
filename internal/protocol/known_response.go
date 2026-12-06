package protocol

import (
	"crypto/rand"

	"rosenpass-go/internal/keyedhash"
	"rosenpass-go/internal/msgs"
)

// knownResponseHashLen is the length of a knownResponseHash.
const knownResponseHashLen = 16

// knownResponseHash identifies a request message, see knownResponseHasher.
type knownResponseHash [knownResponseHashLen]byte

// knownResponseHasher produces knownResponseHash values: a keyed SHAKE256
// hash, truncated to 16 bytes, over the envelope from the message type up to
// (excluding) the cookie field. The key is random per server and the hash is
// only used internally, never sent to peers.
type knownResponseHasher struct {
	key [keyedhash.KeyLen]byte
}

func newKnownResponseHasher() (knownResponseHasher, error) {
	var h knownResponseHasher
	if _, err := rand.Read(h.key[:]); err != nil {
		return knownResponseHasher{}, err
	}
	return h, nil
}

// hash hashes a complete envelope. The cookie field is excluded, the MAC is
// included.
func (h *knownResponseHasher) hash(env msgs.Envelope) (knownResponseHash, error) {
	var full [keyedhash.HashLen]byte
	if err := keyedhash.KeyedShake256(h.key[:], env.Buf[:len(env.Buf)-msgs.CookieSize], full[:]); err != nil {
		return knownResponseHash{}, err
	}
	var out knownResponseHash
	copy(out[:], full[:knownResponseHashLen])
	return out, nil
}

// knownInitConfResponse is a cached EmptyData response to an InitConf. It
// lets a retransmitted InitConf be answered without redoing the handshake.
type knownInitConfResponse struct {
	// receivedAt is when the response was computed.
	receivedAt float64
	// requestMAC identifies the InitConf that triggered the response.
	requestMAC knownResponseHash
	// response is the EmptyData envelope as produced by HandleInitConf,
	// before it was sealed.
	response []byte
}

// lookupKnownInitConfResponse returns the peer and cached EmptyData envelope
// for a request InitConf envelope, if any.
func (s *CryptoServer) lookupKnownInitConfResponse(req msgs.Envelope) (PeerPtr, *knownInitConfResponse, error) {
	h, err := s.knownResponseHasher.hash(req)
	if err != nil {
		return 0, nil, err
	}
	peer, ok := s.knownInitConfIndex[h]
	if !ok {
		return 0, nil, nil
	}
	known := s.peers[peer].knownInitConfResponse
	if known == nil || known.requestMAC != h {
		// Index and peer disagree; treat as miss.
		delete(s.knownInitConfIndex, h)
		return 0, nil, nil
	}
	return peer, known, nil
}

// insertKnownInitConfResponse caches response, an unsealed EmptyData
// envelope, for the InitConf envelope req. It replaces any response cached
// for the peer before.
func (s *CryptoServer) insertKnownInitConfResponse(peer PeerPtr, req msgs.Envelope, response []byte) error {
	h, err := s.knownResponseHasher.hash(req)
	if err != nil {
		return err
	}
	s.removeKnownInitConfResponse(peer)
	s.peers[peer].knownInitConfResponse = &knownInitConfResponse{
		receivedAt: s.Now(),
		requestMAC: h,
		response:   append([]byte(nil), response...),
	}
	s.knownInitConfIndex[h] = peer
	return nil
}

// removeKnownInitConfResponse drops the response cached for peer, if any.
func (s *CryptoServer) removeKnownInitConfResponse(peer PeerPtr) {
	p := s.peers[peer]
	known := p.knownInitConfResponse
	if known == nil {
		return
	}
	p.knownInitConfResponse = nil
	delete(s.knownInitConfIndex, known.requestMAC)
	if known.response != nil {
		clear(known.response)
	}
}
