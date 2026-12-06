package protocol

import (
	"crypto/rand"
	"fmt"
	"time"

	"rosenpass-go/internal/hashdomain"
)

// CryptoServer is the cryptographic core of a Rosenpass node: it holds the
// static key pair, the peers, their sessions, and the biscuit keys.
//
// A CryptoServer is not safe for concurrent use.
type CryptoServer struct {
	// SSKM is the static secret key (mine).
	SSKM []byte
	// SPKM is the static public key (mine).
	SPKM []byte

	// Now returns seconds on the server's monotonic timebase. It may be
	// replaced (before use) to control time in tests.
	Now func() float64

	peers     []*Peer
	peerIndex map[PeerID]PeerPtr
	sidIndex  map[SessionID]PeerPtr

	// peerPollOff is the peer Poll looks at first, so that no peer starves.
	peerPollOff int

	// biscuitCtr fills the biscuit number of every issued biscuit.
	biscuitCtr  BiscuitID
	biscuitKeys [2]cookieStore

	// cookieSecrets derive the cookie values issued to initiators under load
	// (see HandleMsgUnderLoad). They are rotated every CookieSecretEpoch.
	cookieSecrets [2]cookieSecret

	// knownResponseHasher keys the hash that identifies cached responses.
	knownResponseHasher knownResponseHasher
	// knownInitConfIndex maps an InitConf hash to the peer that holds the
	// cached EmptyData response (Peer.knownInitConfResponse).
	knownInitConfIndex map[knownResponseHash]PeerPtr

	// hooks overrides randomness in tests; always nil in production.
	hooks *testHooks
}

// cookieStore is a timestamped random secret, used for biscuit keys.
type cookieStore struct {
	createdAt float64
	value     [KeyLen]byte
}

func newCookieStore() (cookieStore, error) {
	c := cookieStore{createdAt: bce}
	if _, err := rand.Read(c.value[:]); err != nil {
		return cookieStore{}, err
	}
	return c, nil
}

// cookieSecret is a timestamped random secret for DoS-mitigation cookies.
type cookieSecret struct {
	createdAt float64
	value     [CookieSecretLen]byte
}

func newCookieSecret() (cookieSecret, error) {
	c := cookieSecret{createdAt: bce}
	if _, err := rand.Read(c.value[:]); err != nil {
		return cookieSecret{}, err
	}
	return c, nil
}

// erase replaces the secret by a fresh random one and marks it void.
func (c *cookieSecret) erase() error {
	if _, err := rand.Read(c.value[:]); err != nil {
		return err
	}
	c.createdAt = bce
	return nil
}

func (c *cookieStore) randomize(now float64) error {
	if _, err := rand.Read(c.value[:]); err != nil {
		return err
	}
	c.createdAt = now
	return nil
}

// Peer is a party the server can run a key exchange with.
type Peer struct {
	// Ctx is the protocol context mixed in at steps IHI7/IHR7.
	Ctx PeerProtocolContext
	// SPKT is the peer's static public key.
	SPKT []byte
	// Version is the protocol version spoken with this peer.
	Version Version
	// OSKDomainSeparator is mixed into the chaining key to derive the OSK.
	OSKDomainSeparator OskDomainSeparator

	// BiscuitUsed is the last biscuit number accepted in an InitConf; it
	// protects against InitConf replay.
	BiscuitUsed BiscuitID
	// initiationRequested records that Poll already asked the caller to send
	// an initiation; it is cleared by InitiateHandshake.
	initiationRequested bool
	// Session is the last established session.
	Session *Session
	// Handshake is the ongoing handshake in initiator role. Responders keep
	// no handshake state; it lives in the biscuit.
	Handshake *InitiatorHandshake
	// knownInitConfResponse caches the EmptyData response to the last
	// accepted InitConf, so retransmitted InitConf messages get an ack.
	knownInitConfResponse *knownInitConfResponse
}

// PIDT computes the peer ID of this peer.
func (p *Peer) PIDT() (PeerID, error) {
	s, err := suiteFor(p.Version)
	if err != nil {
		return PeerID{}, err
	}
	return peerIDFor(s, p.SPKT)
}

func peerIDFor(s *suite, spk []byte) (PeerID, error) {
	d, err := s.peerID.Mix(spk)
	if err != nil {
		return PeerID{}, err
	}
	return PeerID(d.IntoValue()), nil
}

// InitiatorHandshake holds everything an initiator needs while waiting for
// the responder.
type InitiatorHandshake struct {
	CreatedAt float64
	next      handshakeStage
	Core      HandshakeState
	// ESKI and EPKI are the ephemeral secret and public key (initiator).
	ESKI []byte
	EPKI []byte
	// cookieValue is the value mixed into the envelope cookie field of
	// outgoing messages while this handshake is in flight. It is random until
	// a CookieReply sets it (cookieSet), and valid for PeerCookieValueEpoch.
	cookieValue [cookieValueLen]byte
	cookieSet   bool
	cookieSetAt float64

	// Retransmission state: the last message sent in initiator role.
	txMsg     []byte
	txCount   int
	txRetryAt float64
}

// Session is an established session.
type Session struct {
	CreatedAt float64
	// SIDM and SIDT are our and the peer's session ID.
	SIDM, SIDT SessionID
	Role       HandshakeRole
	// CK is the chaining key at the end of the handshake; the OSK is derived from it.
	CK hashdomain.Namespace

	txkm, txkt [KeyLen]byte // transmission keys (mine/theirs)
	txnm, txnt uint64       // nonces (mine/theirs)
}

// NewCryptoServer creates a server for the given static key pair. The key
// slices are copied.
func NewCryptoServer(sk, pk []byte) (*CryptoServer, error) {
	if len(sk) != staticKEM.skLen || len(pk) != staticKEM.pkLen {
		return nil, ErrInvalidKeyLength
	}
	start := time.Now()
	s := &CryptoServer{
		SSKM:      append([]byte(nil), sk...),
		SPKM:      append([]byte(nil), pk...),
		Now:       func() float64 { return time.Since(start).Seconds() },
		peerIndex: make(map[PeerID]PeerPtr),
		sidIndex:  make(map[SessionID]PeerPtr),

		knownInitConfIndex: make(map[knownResponseHash]PeerPtr),
		// The biscuit counter starts at 1 (little-endian).
		biscuitCtr: BiscuitID{1},
	}
	h, err := newKnownResponseHasher()
	if err != nil {
		return nil, err
	}
	s.knownResponseHasher = h
	for i := range s.biscuitKeys {
		c, err := newCookieStore()
		if err != nil {
			return nil, err
		}
		s.biscuitKeys[i] = c
	}
	for i := range s.cookieSecrets {
		c, err := newCookieSecret()
		if err != nil {
			return nil, err
		}
		s.cookieSecrets[i] = c
	}
	return s, nil
}

// Peer returns the peer behind ptr.
func (s *CryptoServer) Peer(ptr PeerPtr) *Peer { return s.peers[ptr] }

// PIDM computes our own peer ID under the given protocol version.
func (s *CryptoServer) PIDM(v Version) (PeerID, error) {
	su, err := suiteFor(v)
	if err != nil {
		return PeerID{}, err
	}
	return peerIDFor(su, s.SPKM)
}

// AddPeer registers a peer. A nil psk is treated as an all-zero PSK. wg may
// be nil when no WireGuard key binding is used (only relevant for V03).
func (s *CryptoServer) AddPeer(psk *[KeyLen]byte, pk []byte, v Version, osk OskDomainSeparator, wg *WireGuardKeyBinding) (PeerPtr, error) {
	if !v.valid() {
		return 0, ErrUnknownVersion
	}
	if len(pk) != staticKEM.pkLen {
		return 0, ErrInvalidKeyLength
	}
	var key [KeyLen]byte
	if psk != nil {
		key = *psk
	}
	var ctx PeerProtocolContext
	switch v {
	case V02:
		ctx = ContextFromPSK(key)
	default:
		var err error
		ctx, err = DeriveContext(key, s.SPKM, pk, wg, v)
		if err != nil {
			return 0, err
		}
	}
	p := &Peer{
		Ctx:                ctx,
		SPKT:               append([]byte(nil), pk...),
		Version:            v,
		OSKDomainSeparator: osk,
	}
	pid, err := p.PIDT()
	if err != nil {
		return 0, err
	}
	if _, dup := s.peerIndex[pid]; dup {
		return 0, fmt.Errorf("%w: %x", ErrDuplicatePeer, pid[:])
	}
	ptr := PeerPtr(len(s.peers))
	s.peers = append(s.peers, p)
	s.peerIndex[pid] = ptr
	return ptr, nil
}

// FindPeer looks a peer up by its peer ID.
func (s *CryptoServer) FindPeer(id PeerID) (PeerPtr, bool) {
	p, ok := s.peerIndex[id]
	return p, ok
}

// LookupHandshake finds the peer with an ongoing initiator handshake using sid.
func (s *CryptoServer) LookupHandshake(sid SessionID) (PeerPtr, bool) {
	p, ok := s.sidIndex[sid]
	if !ok {
		return 0, false
	}
	hs := s.peers[p].Handshake
	if hs == nil || hs.Core.SIDI != sid {
		return 0, false
	}
	return p, true
}

// LookupSession finds the peer owning the session with local ID sid.
func (s *CryptoServer) LookupSession(sid SessionID) (PeerPtr, bool) {
	p, ok := s.sidIndex[sid]
	if !ok {
		return 0, false
	}
	ses := s.peers[p].Session
	if ses == nil || ses.SIDM != sid {
		return 0, false
	}
	return p, true
}

func (s *CryptoServer) registerSession(id SessionID, peer PeerPtr) error {
	if p, ok := s.sidIndex[id]; ok {
		if p == peer {
			return nil
		}
		return fmt.Errorf("%w: %x", ErrSessionIDInUse, id[:])
	}
	s.sidIndex[id] = peer
	return nil
}

// unregisterSessionIfVacant drops id from the index unless the peer still
// holds a session or handshake that uses it.
func (s *CryptoServer) unregisterSessionIfVacant(id SessionID, peer PeerPtr) {
	p := s.peers[peer]
	if p.Session != nil && p.Session.SIDM == id {
		return
	}
	if p.Handshake != nil && p.Handshake.Core.SIDI == id {
		return
	}
	delete(s.sidIndex, id)
}

// setHandshake installs an initiator handshake, displacing any previous one.
func (s *CryptoServer) setHandshake(peer PeerPtr, hs *InitiatorHandshake) error {
	if err := s.registerSession(hs.Core.SIDI, peer); err != nil {
		return err
	}
	s.takeHandshake(peer)
	s.peers[peer].Handshake = hs
	return nil
}

func (s *CryptoServer) takeHandshake(peer PeerPtr) *InitiatorHandshake {
	p := s.peers[peer]
	hs := p.Handshake
	p.Handshake = nil
	if hs != nil {
		s.unregisterSessionIfVacant(hs.Core.SIDI, peer)
		hs.wipe()
	}
	return hs
}

// setSession installs a session, displacing any previous one.
func (s *CryptoServer) setSession(peer PeerPtr, ses *Session) error {
	s.takeSession(peer)
	if err := s.registerSession(ses.SIDM, peer); err != nil {
		return err
	}
	s.peers[peer].Session = ses
	return nil
}

func (s *CryptoServer) takeSession(peer PeerPtr) *Session {
	p := s.peers[peer]
	ses := p.Session
	p.Session = nil
	if ses != nil {
		s.unregisterSessionIfVacant(ses.SIDM, peer)
		ses.wipe()
	}
	return ses
}

// wipe zeroes handshake secrets that would otherwise linger until GC.
func (hs *InitiatorHandshake) wipe() {
	if hs == nil {
		return
	}
	hs.Core.erase()
	clear(hs.ESKI)
	clear(hs.EPKI)
	clear(hs.cookieValue[:])
	hs.cookieSet = false
	hs.cookieSetAt = 0
	if hs.txMsg != nil {
		clear(hs.txMsg)
		hs.txMsg = nil
	}
}

// wipe zeroes session key material that would otherwise linger until GC.
func (ses *Session) wipe() {
	if ses == nil {
		return
	}
	ses.CK.Clear()
	clear(ses.txkm[:])
	clear(ses.txkt[:])
}

// Close zeroes static keys, biscuit/cookie secrets, peer contexts, and any
// live handshake or session material. The server must not be used afterwards.
func (s *CryptoServer) Close() {
	if s == nil {
		return
	}
	for i := range s.peers {
		ptr := PeerPtr(i)
		s.takeHandshake(ptr)
		s.takeSession(ptr)
		s.removeKnownInitConfResponse(ptr)
		if p := s.peers[i]; p != nil {
			clear(p.Ctx.AsInitiator[:])
			clear(p.Ctx.AsResponder[:])
		}
	}
	clear(s.SSKM)
	clear(s.SPKM)
	for i := range s.biscuitKeys {
		clear(s.biscuitKeys[i].value[:])
		s.biscuitKeys[i].createdAt = bce
	}
	for i := range s.cookieSecrets {
		clear(s.cookieSecrets[i].value[:])
		s.cookieSecrets[i].createdAt = bce
	}
	clear(s.knownResponseHasher.key[:])
}

func randomSessionID() (SessionID, error) {
	var id SessionID
	_, err := rand.Read(id[:])
	return id, err
}

// lifecycle of a time-limited value.
type lifecycle int

const (
	lifecycleVoid lifecycle = iota
	lifecycleDead
	lifecycleRetired
	lifecycleYoung
)

func hasHappened(ev, now float64) bool { return ev-now < EventGrace }

// biscuitLifecycle reports the lifecycle of biscuit key i. A key is young
// for one BiscuitEpoch and retired for another.
func (s *CryptoServer) biscuitLifecycle(i int) lifecycle {
	return lifecycleAt(s.biscuitKeys[i].createdAt, BiscuitEpoch, s.Now())
}

// lifecycleAt reports the lifecycle of a value created at created that is
// young for one epoch and retired for another.
func lifecycleAt(created, epoch, now float64) lifecycle {
	if created < 0 {
		return lifecycleVoid
	}
	retireAt := created + epoch
	dieAt := retireAt + epoch
	switch {
	case hasHappened(dieAt-now, 0):
		return lifecycleDead
	case hasHappened(retireAt-now, 0):
		return lifecycleRetired
	default:
		return lifecycleYoung
	}
}

// activeBiscuitKey returns the index of the biscuit key to encrypt with,
// replacing the oldest key by a fresh one if no key is young.
func (s *CryptoServer) activeBiscuitKey() (int, error) {
	t, u := s.biscuitKeys[0].createdAt, s.biscuitKeys[1].createdAt

	// Prefer the youngest key, the first one in case of a tie.
	r := 1
	if t >= u {
		r = 0
	}
	if s.biscuitLifecycle(r) == lifecycleYoung {
		return r, nil
	}

	// Otherwise replace the oldest, the last one in case of a tie.
	r = 1
	if t < u {
		r = 0
	}
	if err := s.biscuitKeys[r].randomize(s.Now()); err != nil {
		return 0, err
	}
	s.hooks.overrideBiscuitKey(s.biscuitKeys[r].value[:])
	return r, nil
}

// activeOrRetiredCookieSecrets returns the indices of the cookie secrets that
// are young or retired, youngest first (the first one in case of a tie). If
// there is none, the oldest secret is replaced by a fresh one, so at least
// one usable secret is always returned. Unused slots are -1.
func (s *CryptoServer) activeOrRetiredCookieSecrets() ([2]int, error) {
	t, u := s.cookieSecrets[0].createdAt, s.cookieSecrets[1].createdAt
	out := [2]int{-1, -1}
	n := 0
	usable := func(i int) bool {
		l := lifecycleAt(s.cookieSecrets[i].createdAt, CookieSecretEpoch, s.Now())
		return l == lifecycleYoung || l == lifecycleRetired
	}

	young, old := 1, 0
	if t >= u {
		young, old = 0, 1
	}
	if usable(young) {
		out[n] = young
		n++
	}
	if usable(old) {
		out[n] = old
		n++
	}
	if n == 0 {
		// Reap the oldest secret and spawn a new young one.
		if _, err := rand.Read(s.cookieSecrets[old].value[:]); err != nil {
			return out, err
		}
		s.cookieSecrets[old].createdAt = s.Now()
		out[0] = old
	}
	return out, nil
}
