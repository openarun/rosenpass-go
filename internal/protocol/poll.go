package protocol

import (
	"errors"
	"math"
	"math/rand/v2"

	"rosenpass-go/internal/msgs"
)

// Timing constants (seconds), see protocol/constants.rs.
const (
	// RekeyAfterTimeResponder is when a session in responder role is retired,
	// i.e. when a new handshake is started.
	RekeyAfterTimeResponder = 120.0
	// RekeyAfterTimeInitiator is when a session in initiator role is retired.
	// It is ten seconds later than the responder value, so the parties usually
	// switch roles after every handshake.
	RekeyAfterTimeInitiator = 130.0
	// RejectAfterTime is when a session or handshake is discarded.
	RejectAfterTime = 180.0

	// Retransmission delays of the initiator.
	RetransmitDelayGrowth = 2.0
	RetransmitDelayBegin  = 0.5
	RetransmitDelayEnd    = 10.0
	RetransmitDelayJitter = 0.5

	// CookieSecretEpoch is how long a server cookie secret stays young (and,
	// again, retired).
	CookieSecretEpoch = 120.0
	// PeerCookieValueEpoch is how long a cookie value received in a
	// CookieReply is used by the initiator.
	PeerCookieValueEpoch = 120.0

	// Unending is the sleep time returned when there is nothing to wait for.
	Unending = 3600.0 * 24.0 * 365.0 * 10.0
)

// PollKind says what the caller of Poll must do.
type PollKind int

const (
	// PollSleep: wait for IO until Sleep seconds have passed, then poll again.
	PollSleep PollKind = iota
	// PollDeleteKey: erase the key exchanged with Peer, then poll again.
	PollDeleteKey
	// PollSendInitiation: call InitiateHandshake for Peer and transmit the result.
	PollSendInitiation
	// PollSendRetransmission: call RetransmitHandshake for Peer and transmit
	// the result.
	PollSendRetransmission
)

// PollResult is returned by Poll.
type PollResult struct {
	Kind  PollKind
	Peer  PeerPtr
	Sleep float64
}

// ErrNoHandshake is returned when there is nothing to retransmit.
var ErrNoHandshake = errors.New("protocol: no current handshake for peer")

// Poll tells the caller what to do next. Any action other than PollSleep must
// be carried out before polling again.
func (s *CryptoServer) Poll() PollResult {
	sleep := Unending
	n := len(s.peers)
	for i := 0; i < n; i++ {
		idx := (s.peerPollOff + i) % n
		res := s.pollPeer(PeerPtr(idx))
		if res.Kind != PollSleep {
			s.peerPollOff = idx + 1
			return res
		}
		sleep = math.Min(sleep, res.Sleep)
	}
	s.peerPollOff = 0
	// Erase dead cookie secrets.
	for i := range s.cookieSecrets {
		c := &s.cookieSecrets[i]
		if c.createdAt < 0 {
			continue
		}
		left := c.createdAt + 2*CookieSecretEpoch - s.Now()
		if hasHappened(left, 0) {
			_ = c.erase()
		} else {
			sleep = math.Min(sleep, left)
		}
	}

	// Biscuit keys are rotated lazily when used, so there is nothing to wait for.
	return PollResult{Kind: PollSleep, Sleep: sleep}
}

func (s *CryptoServer) pollPeer(ptr PeerPtr) PollResult {
	p := s.peers[ptr]
	now := s.Now()
	sleep := Unending

	// Silently erase old handshakes.
	if hs := p.Handshake; hs != nil {
		left := hs.CreatedAt + RejectAfterTime - now
		if hasHappened(left, 0) {
			s.takeHandshake(ptr)
		} else {
			sleep = math.Min(sleep, left)
		}
	}

	// Erase stale cached InitConf responses.
	if known := p.knownInitConfResponse; known != nil {
		left := known.receivedAt + RekeyAfterTimeResponder - now
		if hasHappened(left, 0) {
			s.removeKnownInitConfResponse(ptr)
		} else {
			sleep = math.Min(sleep, left)
		}
	}

	// Erase old sessions.
	if ses := p.Session; ses != nil {
		left := ses.CreatedAt + RejectAfterTime - now
		if hasHappened(left, 0) {
			s.takeSession(ptr)
			return PollResult{Kind: PollDeleteKey, Peer: ptr}
		}
		sleep = math.Min(sleep, left)
	}

	// Initiate a handshake unless one was requested already, once the
	// session has become old (or does not exist) and there is no handshake
	// in flight.
	wait := 0.0
	if p.initiationRequested {
		wait = Unending
	}
	if ses := p.Session; ses != nil {
		wait = math.Max(wait, ses.retireAt()-now)
	}
	if hs := p.Handshake; hs != nil {
		wait = math.Max(wait, hs.CreatedAt+RejectAfterTime-now)
	}
	if hasHappened(wait, 0) {
		p.initiationRequested = true
		return PollResult{Kind: PollSendInitiation, Peer: ptr}
	}
	sleep = math.Min(sleep, wait)

	// Retransmit the current handshake message.
	if hs := p.Handshake; hs != nil && hs.txMsg != nil {
		left := hs.txRetryAt - now
		if hasHappened(left, 0) {
			// Registered even if the caller ignores the request.
			s.registerRetransmission(hs)
			return PollResult{Kind: PollSendRetransmission, Peer: ptr}
		}
		sleep = math.Min(sleep, left)
	}

	return PollResult{Kind: PollSleep, Sleep: math.Max(sleep, 0)}
}

func (ses *Session) retireAt() float64 {
	wait := RekeyAfterTimeResponder
	if ses.Role == RoleInitiator {
		wait = RekeyAfterTimeInitiator
	}
	return ses.CreatedAt + wait
}

// RetransmitHandshake copies the last handshake message sent to peer into
// txBuf and returns its length.
func (s *CryptoServer) RetransmitHandshake(peer PeerPtr, txBuf []byte) (int, error) {
	hs := s.peers[peer].Handshake
	if hs == nil || hs.txMsg == nil {
		return 0, ErrNoHandshake
	}
	if len(txBuf) < len(hs.txMsg) {
		return 0, ErrBufferSize
	}
	n := copy(txBuf, hs.txMsg)
	// Refresh the cookie, which may have changed since the message was sent,
	// e.g. in response to a CookieReply.
	if err := s.sealCookie(peer, msgs.Envelope{Buf: txBuf[:n]}); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *CryptoServer) storeForRetransmission(peer PeerPtr, msg []byte) {
	hs := s.peers[peer].Handshake
	if hs == nil {
		return
	}
	hs.txMsg = append(hs.txMsg[:0], msg...)
	hs.txCount = 0
	s.registerRetransmission(hs)
}

// registerRetransmission schedules the next retransmission: exponential
// increase from RetransmitDelayBegin to RetransmitDelayEnd, ±50% jitter.
func (s *CryptoServer) registerRetransmission(hs *InitiatorHandshake) {
	steps := math.Log(RetransmitDelayEnd/RetransmitDelayBegin) / math.Log(RetransmitDelayGrowth)
	delay := RetransmitDelayBegin *
		math.Pow(RetransmitDelayGrowth, math.Min(steps, float64(hs.txCount))) *
		RetransmitDelayJitter * (rand.Float64() + 1.0)
	hs.txRetryAt = s.Now() + delay
	hs.txCount++
}
