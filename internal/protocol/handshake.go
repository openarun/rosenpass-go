package protocol

import (
	"crypto/rand"
	"fmt"

	"rosenpass-go/internal/aead"
	"rosenpass-go/internal/hashdomain"
	"rosenpass-go/internal/msgs"
)

// zeroNonce is the all-zero 12-byte nonce used by encrypt_and_mix. Reuse is
// safe because every call derives a fresh key from the chaining key.
var zeroNonce [aead.NonceLen]byte

// HandshakeState is the core cryptographic state of an ongoing handshake.
//
// The responder is stateless and stores this state inside a biscuit; the
// initiator wraps it in InitiatorHandshake.
type HandshakeState struct {
	SIDI SessionID
	SIDR SessionID

	// ck is the chaining key. It also carries the keyed hash selection.
	ck hashdomain.Namespace
	s  *suite

	// hooks overrides randomness in tests; always nil in production.
	hooks *testHooks
}

func newHandshakeState(s *suite) HandshakeState {
	return HandshakeState{ck: hashdomain.Zero(s.kind).Dup(), s: s}
}

// erase replaces the chaining key with zeros.
func (hs *HandshakeState) erase() {
	hs.ck = hashdomain.Zero(hs.s.kind).Dup()
}

// init initialises the chaining key from the protocol string and the
// responder's static public key.
func (hs *HandshakeState) init(spkr []byte) error {
	d, err := hs.s.ckInit.Mix(spkr)
	if err != nil {
		return err
	}
	hs.ck = d.Dup()
	return nil
}

// mix folds each value, in order, into the chaining key:
// ck = H(H(ck, mixSeparator), value).
func (hs *HandshakeState) mix(values ...[]byte) error {
	for _, a := range values {
		d, err := hs.ck.Mix(hs.s.mixSep[:])
		if err != nil {
			return err
		}
		d, err = d.Mix(a)
		if err != nil {
			return err
		}
		hs.ck = d.Dup()
	}
	return nil
}

// handshakeKey derives the AEAD key for the current chaining key.
func (hs *HandshakeState) handshakeKey() ([KeyLen]byte, error) {
	d, err := hs.ck.Mix(hs.s.hsEnc[:])
	if err != nil {
		return [KeyLen]byte{}, err
	}
	return d.IntoValue(), nil
}

// encryptAndMix encrypts pt into ct (len(pt)+TagLen bytes, no additional
// data, zero nonce) under a key derived from the chaining key, then mixes the
// ciphertext into the chaining key.
func (hs *HandshakeState) encryptAndMix(ct, pt []byte) error {
	if len(ct) != len(pt)+aead.TagLen {
		return fmt.Errorf("protocol: encrypt_and_mix: ciphertext buffer is %d bytes, want %d", len(ct), len(pt)+aead.TagLen)
	}
	k, err := hs.handshakeKey()
	if err != nil {
		return err
	}
	defer clear(k[:])
	out, err := aead.Encrypt(k[:], zeroNonce[:], nil, pt, nil)
	if err != nil {
		return err
	}
	copy(ct, out)
	return hs.mix(ct)
}

// decryptAndMix is the counterpart of encryptAndMix. The chaining key only
// advances if authentication succeeds.
func (hs *HandshakeState) decryptAndMix(ct []byte) ([]byte, error) {
	k, err := hs.handshakeKey()
	if err != nil {
		return nil, err
	}
	defer clear(k[:])
	pt, err := aead.Decrypt(k[:], zeroNonce[:], nil, ct, nil)
	if err != nil {
		return nil, err
	}
	if err := hs.mix(ct); err != nil {
		return nil, err
	}
	return pt, nil
}

// encapsAndMix encapsulates to pk, writes the ciphertext into ct, and mixes
// pk, the shared key, and the ciphertext (in that order) into the chaining key.
func (hs *HandshakeState) encapsAndMix(k kemOps, ct, pk []byte) error {
	var shk [KeyLen]byte
	defer clear(shk[:])
	if err := k.encaps(ct, shk[:], pk); err != nil {
		return err
	}
	hs.hooks.overrideEncaps(ct, shk[:])
	return hs.mix(pk, shk[:], ct)
}

// decapsAndMix decapsulates ct with sk and mixes pk, the shared key, and the
// ciphertext (in that order) into the chaining key.
func (hs *HandshakeState) decapsAndMix(k kemOps, sk, pk, ct []byte) error {
	var shk [KeyLen]byte
	defer clear(shk[:])
	if err := k.decaps(shk[:], ct, sk); err != nil {
		return err
	}
	return hs.mix(pk, shk[:], ct)
}

// biscuitAD computes the additional data that binds a biscuit to the
// responder's static key and both session IDs.
func (hs *HandshakeState) biscuitAD(spkm []byte, sidi, sidr SessionID) ([KeyLen]byte, error) {
	return biscuitAD(hs.s, spkm, sidi, sidr)
}

func biscuitAD(s *suite, spkm []byte, sidi, sidr SessionID) ([KeyLen]byte, error) {
	d, err := s.biscuitAD.Mix(spkm)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	d, err = d.MixMany(sidi[:], sidr[:])
	if err != nil {
		return [KeyLen]byte{}, err
	}
	return d.IntoValue(), nil
}

// storeBiscuit seals the chaining key (plus the initiator's peer ID and a
// fresh biscuit number) into biscuitCT, then mixes biscuitCT into the chaining
// key. biscuitCT is nonce(24) || ciphertext || tag(16).
func (hs *HandshakeState) storeBiscuit(srv *CryptoServer, peer PeerPtr, biscuitCT []byte) error {
	if len(biscuitCT) != msgs.BiscuitCTLen {
		return ErrBufferSize
	}
	p := srv.peers[peer]

	pt := make([]byte, msgs.BiscuitPTLen)
	defer clear(pt)
	bpt := msgs.Biscuit{PT: pt}
	pidt, err := p.PIDT()
	if err != nil {
		return err
	}
	copy(bpt.PIDI(), pidt[:])
	copy(bpt.BiscuitNo(), srv.biscuitCtr[:])
	ck := hs.ck.Value()
	copy(bpt.CK(), ck[:])
	clear(ck[:])

	ad, err := hs.biscuitAD(srv.SPKM, hs.SIDI, hs.SIDR)
	if err != nil {
		return err
	}

	// Consume the biscuit number.
	incrementLE(srv.biscuitCtr[:])

	// The top bit of the nonce selects the biscuit key.
	bk, err := srv.activeBiscuitKey()
	if err != nil {
		return err
	}
	var n [aead.XNonceLen]byte
	if _, err := rand.Read(n[:]); err != nil {
		return err
	}
	srv.hooks.overrideBiscuitNonce(n[:])
	n[0] &= 0b0111_1111
	n[0] |= byte(bk&1) << 7

	ct, err := aead.EncryptX(srv.biscuitKeys[bk].value[:], n[:], ad[:], pt, nil)
	if err != nil {
		return err
	}
	copy(biscuitCT[:aead.XNonceLen], n[:])
	copy(biscuitCT[aead.XNonceLen:], ct)
	return hs.mix(biscuitCT)
}

// loadBiscuit restores the state stored by storeBiscuit. It returns the
// initiator's peer, the biscuit number, and the handshake state with
// biscuitCT already mixed in.
func loadBiscuit(srv *CryptoServer, biscuitCT []byte, sidi, sidr SessionID, s *suite) (PeerPtr, BiscuitID, HandshakeState, error) {
	var zeroNo BiscuitID
	if len(biscuitCT) != msgs.BiscuitCTLen {
		return 0, zeroNo, HandshakeState{}, ErrBufferSize
	}
	bk := int((biscuitCT[0] & 0b1000_0000) >> 7)

	ad, err := biscuitAD(s, srv.SPKM, sidi, sidr)
	if err != nil {
		return 0, zeroNo, HandshakeState{}, err
	}
	pt, err := aead.DecryptX(srv.biscuitKeys[bk].value[:], biscuitCT[:aead.XNonceLen], ad[:], biscuitCT[aead.XNonceLen:], nil)
	if err != nil {
		return 0, zeroNo, HandshakeState{}, err
	}
	defer clear(pt)
	if len(pt) != msgs.BiscuitPTLen {
		return 0, zeroNo, HandshakeState{}, ErrBufferSize
	}
	bpt := msgs.Biscuit{PT: pt}

	var pid PeerID
	copy(pid[:], bpt.PIDI())
	var no BiscuitID
	copy(no[:], bpt.BiscuitNo())

	peer, ok := srv.FindPeer(pid)
	if !ok {
		return 0, zeroNo, HandshakeState{}, fmt.Errorf("%w: could not decode biscuit for peer %x", ErrNoSuchPeer, pid[:])
	}

	var ck [KeyLen]byte
	copy(ck[:], bpt.CK())
	hs := HandshakeState{
		SIDI: sidi,
		SIDR: sidr,
		ck:   hashdomain.NamespaceFromValue(s.kind, ck),
		s:    s,
	}
	clear(ck[:])
	if err := hs.mix(biscuitCT); err != nil {
		return 0, zeroNo, HandshakeState{}, err
	}
	return peer, no, hs, nil
}

// enterLive derives the transport keys and returns the established session.
func (hs HandshakeState) enterLive(srv *CryptoServer, role HandshakeRole) (*Session, error) {
	tki, err := hs.ck.Mix(hs.s.iniEnc[:])
	if err != nil {
		return nil, err
	}
	tkr, err := hs.ck.Mix(hs.s.resEnc[:])
	if err != nil {
		return nil, err
	}
	ses := &Session{
		CreatedAt: srv.Now(),
		Role:      role,
		CK:        hs.ck,
	}
	switch role {
	case RoleInitiator:
		ses.SIDM, ses.SIDT = hs.SIDI, hs.SIDR
		ses.txkm, ses.txkt = tki.IntoValue(), tkr.IntoValue()
	default:
		ses.SIDM, ses.SIDT = hs.SIDR, hs.SIDI
		ses.txkm, ses.txkt = tkr.IntoValue(), tki.IntoValue()
	}
	return ses, nil
}

// incrementLE adds one to a little-endian counter, wrapping on overflow.
func incrementLE(v []byte) {
	carry := byte(1)
	for i := range v {
		sum := uint16(v[i]) + uint16(carry)
		v[i] = byte(sum)
		carry = byte(sum >> 8)
	}
}

// compareLE compares two equal-length little-endian numbers in constant time:
// every byte is visited and there is no data-dependent branch. It returns 1 if
// a > b, 0 if equal, and -1 if a < b.
func compareLE(a, b []byte) int {
	if len(a) != len(b) {
		panic("protocol: compareLE: length mismatch")
	}
	var gt, lt int // 0 or 1; set by the most significant differing byte
	for i := 0; i < len(a); i++ {
		// Bytes are visited least significant first, so a later (more
		// significant) difference overrides an earlier one.
		x, y := int(a[i]), int(b[i])
		g := ((y - x) >> 31) & 1 // 1 if x > y
		l := ((x - y) >> 31) & 1 // 1 if x < y
		diff := g | l
		gt = (gt &^ -diff) | (g & -diff)
		lt = (lt &^ -diff) | (l & -diff)
	}
	return gt - lt
}
