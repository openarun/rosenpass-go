package protocol

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"

	"rosenpass-go/internal/aead"
	"rosenpass-go/internal/msgs"
)

// The handlers below implement the cryptographic core of the protocol. They
// operate on payload views (without the envelope) and use the step names of
// the whitepaper (IHI1, IHR4, ...) as in the Rust implementation.

// HandleInitiation starts a handshake as initiator: it fills ih (InitHello
// payload) and stores the handshake state in the peer.
func (s *CryptoServer) HandleInitiation(peer PeerPtr, ih msgs.InitHello) (PeerPtr, error) {
	if len(ih.Payload) != msgs.InitHelloPayloadLen {
		return 0, ErrBufferSize
	}
	p := s.peers[peer]
	su, err := suiteFor(p.Version)
	if err != nil {
		return 0, err
	}

	hs := &InitiatorHandshake{
		CreatedAt: s.Now(),
		next:      stageRespHello,
		Core:      newHandshakeState(su),
	}
	hs.Core.hooks = s.hooks
	if _, err := rand.Read(hs.cookieValue[:]); err != nil {
		return 0, err
	}
	s.hooks.overrideCookieValue(hs.cookieValue[:])

	// IHI1
	if err := hs.Core.init(p.SPKT); err != nil {
		return 0, err
	}

	// IHI2
	if hs.Core.SIDI, err = randomSessionID(); err != nil {
		return 0, err
	}
	s.hooks.overrideSIDI(&hs.Core.SIDI)
	copy(ih.SIDI(), hs.Core.SIDI[:])

	// IHI3
	hs.ESKI = make([]byte, su.kem.skLen)
	hs.EPKI = make([]byte, su.kem.pkLen)
	if err := su.kem.keygen(hs.EPKI, hs.ESKI); err != nil {
		return 0, err
	}
	s.hooks.overrideEphemeralKeys(hs.EPKI, hs.ESKI)
	copy(ih.EPKI(), hs.EPKI)

	// IHI4
	if err := hs.Core.mix(ih.SIDI(), ih.EPKI()); err != nil {
		return 0, err
	}

	// IHI5
	if err := hs.Core.encapsAndMix(staticKEM, ih.SCTR(), p.SPKT); err != nil {
		return 0, err
	}

	// IHI6
	pidm, err := s.PIDM(p.Version)
	if err != nil {
		return 0, err
	}
	if err := hs.Core.encryptAndMix(ih.PIDICT(), pidm[:]); err != nil {
		return 0, err
	}

	// IHI7
	if err := hs.Core.mix(s.SPKM, p.Ctx.AsInitiator[:]); err != nil {
		return 0, err
	}

	// IHI8
	if err := hs.Core.encryptAndMix(ih.Auth(), nil); err != nil {
		return 0, err
	}

	// Install the handshake last so a prior error leaves the peer untouched.
	if err := s.setHandshake(peer, hs); err != nil {
		return 0, err
	}
	return peer, nil
}

// HandleInitHello processes an InitHello on the responder side and fills the
// RespHello payload rh. The responder keeps no handshake state; it is stored
// in the biscuit inside rh. v is the protocol version the caller assumes the
// initiator uses.
func (s *CryptoServer) HandleInitHello(ih msgs.InitHello, rh msgs.RespHello, v Version) (PeerPtr, error) {
	if len(ih.Payload) != msgs.InitHelloPayloadLen || len(rh.Payload) != msgs.RespHelloPayloadLen {
		return 0, ErrBufferSize
	}
	su, err := suiteFor(v)
	if err != nil {
		return 0, err
	}

	core := newHandshakeState(su)
	core.hooks = s.hooks
	copy(core.SIDI[:], ih.SIDI())

	// IHR1
	if err := core.init(s.SPKM); err != nil {
		return 0, err
	}

	// IHR4
	if err := core.mix(ih.SIDI(), ih.EPKI()); err != nil {
		return 0, err
	}

	// IHR5
	if err := core.decapsAndMix(staticKEM, s.SSKM, s.SPKM, ih.SCTR()); err != nil {
		return 0, err
	}

	// IHR6
	pidBytes, err := core.decryptAndMix(ih.PIDICT())
	if err != nil {
		return 0, err
	}
	var pid PeerID
	copy(pid[:], pidBytes)
	peer, ok := s.FindPeer(pid)
	if !ok {
		return 0, fmt.Errorf("%w %x", ErrNoSuchPeer, pid[:])
	}
	p := s.peers[peer]
	if p.Version != v {
		return 0, ErrVersionMismatch
	}

	// IHR7
	if err := core.mix(p.SPKT, p.Ctx.AsResponder[:]); err != nil {
		return 0, err
	}

	// IHR8
	if _, err := core.decryptAndMix(ih.Auth()); err != nil {
		return 0, err
	}

	// RHR1
	if core.SIDR, err = randomSessionID(); err != nil {
		return 0, err
	}
	s.hooks.overrideSIDR(&core.SIDR)
	copy(rh.SIDI(), core.SIDI[:])
	copy(rh.SIDR(), core.SIDR[:])

	// RHR3
	if err := core.mix(rh.SIDR(), rh.SIDI()); err != nil {
		return 0, err
	}

	// RHR4
	if err := core.encapsAndMix(su.kem, rh.ECTI(), ih.EPKI()); err != nil {
		return 0, err
	}

	// RHR5
	if err := core.encapsAndMix(staticKEM, rh.SCTI(), p.SPKT); err != nil {
		return 0, err
	}

	// RHR6
	if err := core.storeBiscuit(s, peer, rh.BiscuitCT()); err != nil {
		return 0, err
	}

	// RHR7
	if err := core.encryptAndMix(rh.Auth(), nil); err != nil {
		return 0, err
	}
	return peer, nil
}

// HandleRespHello processes a RespHello on the initiator side and fills the
// InitConf payload ic. On success the initiator has an established session.
func (s *CryptoServer) HandleRespHello(rh msgs.RespHello, ic msgs.InitConf) (PeerPtr, error) {
	if len(rh.Payload) != msgs.RespHelloPayloadLen || len(ic.Payload) != msgs.InitConfPayloadLen {
		return 0, ErrBufferSize
	}

	// RHI2
	var sidi SessionID
	copy(sidi[:], rh.SIDI())
	peer, ok := s.LookupHandshake(sidi)
	if !ok {
		return 0, fmt.Errorf("%w: got RespHello for non-existent session %x", ErrNoSuchSession, sidi[:])
	}
	p := s.peers[peer]
	ihs := p.Handshake
	if ihs.next != stageRespHello {
		return 0, fmt.Errorf("%w: session %x expected %s, got %s", ErrUnexpectedMsg, sidi[:], ihs.next, stageRespHello)
	}
	su := ihs.Core.s

	core := ihs.Core
	copy(core.SIDR[:], rh.SIDR())

	// RHI3
	if err := core.mix(rh.SIDR(), rh.SIDI()); err != nil {
		return 0, err
	}

	// RHI4
	if err := core.decapsAndMix(su.kem, ihs.ESKI, ihs.EPKI, rh.ECTI()); err != nil {
		return 0, err
	}

	// RHI5
	if err := core.decapsAndMix(staticKEM, s.SSKM, s.SPKM, rh.SCTI()); err != nil {
		return 0, err
	}

	// RHI6
	if err := core.mix(rh.BiscuitCT()); err != nil {
		return 0, err
	}

	// RHI7
	if _, err := core.decryptAndMix(rh.Auth()); err != nil {
		return 0, err
	}

	copy(ic.SIDI(), rh.SIDI())
	copy(ic.SIDR(), rh.SIDR())

	// ICI3
	if err := core.mix(ic.SIDI(), ic.SIDR()); err != nil {
		return 0, err
	}
	copy(ic.BiscuitCT(), rh.BiscuitCT())

	// ICI4
	if err := core.encryptAndMix(ic.Auth(), nil); err != nil {
		return 0, err
	}

	// Split: move the secrets into the session. The InitiatorHandshake is
	// kept (with an erased chaining key) because the InitConf message may
	// still have to be retransmitted.

	// ICI7
	ses, err := core.enterLive(s, RoleInitiator)
	if err != nil {
		return 0, err
	}
	if err := s.setSession(peer, ses); err != nil {
		return 0, err
	}
	ihs.Core.erase()
	ihs.next = stageRespConf
	clear(ihs.ESKI)
	return peer, nil
}

// HandleInitConf processes an InitConf on the responder side and fills the
// EmptyData payload rc (responder confirmation). This concludes the
// handshake on the cryptographic level. v is the protocol version the caller
// assumes the initiator uses.
func (s *CryptoServer) HandleInitConf(ic msgs.InitConf, rc msgs.EmptyData, v Version) (PeerPtr, error) {
	if len(ic.Payload) != msgs.InitConfPayloadLen || len(rc.Payload) != msgs.EmptyDataPayloadLen {
		return 0, ErrBufferSize
	}
	su, err := suiteFor(v)
	if err != nil {
		return 0, err
	}
	var sidi, sidr SessionID
	copy(sidi[:], ic.SIDI())
	copy(sidr[:], ic.SIDR())

	// (peer, bn) <- LoadBiscuit(InitConf.biscuit)
	// ICR1
	peer, biscuitNo, core, err := loadBiscuit(s, ic.BiscuitCT(), sidi, sidr, su)
	if err != nil {
		return 0, err
	}
	p := s.peers[peer]
	if p.Version != v {
		return 0, ErrVersionMismatch
	}

	// ICR2
	var scratch [aead.TagLen]byte
	if err := core.encryptAndMix(scratch[:], nil); err != nil {
		return 0, err
	}

	// ICR3
	if err := core.mix(ic.SIDI(), ic.SIDR()); err != nil {
		return 0, err
	}

	// ICR4
	if _, err := core.decryptAndMix(ic.Auth()); err != nil {
		return 0, err
	}

	// ICR5: defend against replay attacks.
	if compareLE(biscuitNo[:], p.BiscuitUsed[:]) <= 0 {
		return 0, ErrOutdatedBiscuit
	}

	// ICR6
	p.BiscuitUsed = biscuitNo

	// ICR7
	ses, err := core.enterLive(s, RoleResponder)
	if err != nil {
		return 0, err
	}
	if err := s.setSession(peer, ses); err != nil {
		return 0, err
	}
	// Abort any ongoing handshake in initiator role.
	s.takeHandshake(peer)

	// Send the acknowledgement: an empty AEAD message on the new session.
	copy(rc.SID(), ses.SIDT[:])
	binary.LittleEndian.PutUint64(rc.CTR(), ses.txnm)
	nonce := emptyDataNonce(rc.CTR())
	ses.txnm++ // increment before encryption, in case an error occurs

	out, err := aead.Encrypt(ses.txkm[:], nonce[:], nil, nil, nil)
	if err != nil {
		return 0, err
	}
	copy(rc.Auth(), out)
	return peer, nil
}

// HandleRespConf processes an EmptyData (responder confirmation) message.
// env is the complete envelope; its MAC is verified here.
func (s *CryptoServer) HandleRespConf(env msgs.Envelope) (PeerPtr, error) {
	if len(env.Buf) != msgs.EmptyDataLen {
		return 0, ErrBufferSize
	}
	rc := msgs.EmptyData{Payload: env.Payload()}
	var sid SessionID
	copy(sid[:], rc.SID())

	peer, ok := s.LookupHandshake(sid)
	if !ok {
		return 0, fmt.Errorf("%w: got RespConf for non-existent session %x", ErrNoSuchSession, sid[:])
	}
	p := s.peers[peer]
	valid, err := s.checkSeal(env, p.Version)
	if err != nil {
		return 0, err
	}
	if !valid {
		return 0, ErrSealBroken
	}

	hs := p.Handshake
	if hs == nil {
		return 0, fmt.Errorf("%w: got RespConf for non-existent handshake %x", ErrNoSuchSession, sid[:])
	}
	if hs.next != stageRespConf {
		return 0, fmt.Errorf("%w: session %x expected %s, got %s", ErrUnexpectedMsg, sid[:], hs.next, stageRespConf)
	}

	ses := p.Session
	if ses == nil {
		return 0, fmt.Errorf("%w: cannot validate EmptyData for %x", ErrNoSession, sid[:])
	}
	n := binary.LittleEndian.Uint64(rc.CTR())
	if n < ses.txnt {
		return 0, ErrStaleNonce
	}
	nonce := emptyDataNonce(rc.CTR())
	if _, err := aead.Decrypt(ses.txkt[:], nonce[:], nil, rc.Auth(), nil); err != nil {
		return 0, err
	}
	ses.txnt = n

	// Retransmission of InitConf can stop now.
	s.takeHandshake(peer)
	return peer, nil
}

// emptyDataNonce builds the 12-byte AEAD nonce for EmptyData: the 8-byte
// counter followed by four zero bytes.
func emptyDataNonce(ctr []byte) [aead.NonceLen]byte {
	var n [aead.NonceLen]byte
	copy(n[:8], ctr)
	return n
}
