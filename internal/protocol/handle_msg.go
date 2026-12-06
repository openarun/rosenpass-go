package protocol

import (
	"errors"
	"fmt"

	"rosenpass-go/internal/msgs"
)

var (
	errEmptyMsg       = errors.New("protocol: received empty message, ignoring it")
	errNoActiveCookie = errors.New("protocol: no active cookie value found")
)

// HandleMsgResult is returned by HandleMsg.
type HandleMsgResult struct {
	// Exchanged is set if a key was exchanged with ExchangedWith as a result
	// of the message; the OSK is then available via CryptoServer.OSK.
	Exchanged     bool
	ExchangedWith PeerPtr
	// RespLen is the length of the response written to the tx buffer, or 0
	// if there is no response.
	RespLen int
}

// handshakeVersionsInOrder is the order in which the version of an incoming
// InitHello/InitConf is guessed. The sender's version is not on the wire, so
// as in the Rust implementation SHAKE256 (V03) is tried before BLAKE2b (V02).
var handshakeVersionsInOrder = [...]Version{V03, V02}

// InitiateHandshake starts a handshake with peer, writing a sealed InitHello
// into txBuf. It returns the message length. Any ongoing handshake with the
// peer is displaced.
func (s *CryptoServer) InitiateHandshake(peer PeerPtr, txBuf []byte) (int, error) {
	if len(txBuf) < msgs.InitHelloLen {
		return 0, ErrBufferSize
	}
	env := newEnvelope(txBuf, msgs.InitHelloLen)
	if _, err := s.HandleInitiation(peer, msgs.InitHello{Payload: env.Payload()}); err != nil {
		return 0, err
	}
	n, err := s.sealAndCommit(peer, msgs.MsgInitHello, env)
	if err != nil {
		return 0, err
	}
	s.peers[peer].initiationRequested = false
	s.storeForRetransmission(peer, txBuf[:n])
	return n, nil
}

// HandleMsg processes one received message and writes the response, if any,
// into txBuf. txBuf must be large enough for the largest response
// (msgs.MaxMessageLen is always sufficient).
//
// Unlike the Rust implementation, the envelope MAC is verified before the
// expensive handshake processing and before any server state is modified.
func (s *CryptoServer) HandleMsg(rx, txBuf []byte) (HandleMsgResult, error) {
	if len(rx) == 0 {
		return HandleMsgResult{}, errEmptyMsg
	}
	switch rx[0] {
	case msgs.MsgInitHello:
		return s.handleMsgInitHello(rx, txBuf)
	case msgs.MsgRespHello:
		return s.handleMsgRespHello(rx, txBuf)
	case msgs.MsgInitConf:
		return s.handleMsgInitConf(rx, txBuf)
	case msgs.MsgEmptyData:
		if len(rx) != msgs.EmptyDataLen {
			return HandleMsgResult{}, ErrBufferSize
		}
		peer, err := s.HandleRespConf(msgs.Envelope{Buf: rx})
		if err != nil {
			return HandleMsgResult{}, err
		}
		return HandleMsgResult{ExchangedWith: peer}, nil
	case msgs.MsgCookieReply:
		peer, err := s.HandleCookieReply(rx)
		if err != nil {
			return HandleMsgResult{}, err
		}
		return HandleMsgResult{ExchangedWith: peer}, nil
	default:
		return HandleMsgResult{}, fmt.Errorf("protocol: invalid message type 0x%02x", rx[0])
	}
}

func (s *CryptoServer) handleMsgInitHello(rx, txBuf []byte) (HandleMsgResult, error) {
	if len(rx) != msgs.InitHelloLen || len(txBuf) < msgs.RespHelloLen {
		return HandleMsgResult{}, ErrBufferSize
	}
	in := msgs.Envelope{Buf: rx}
	out := newEnvelope(txBuf, msgs.RespHelloLen)

	var handlerErr error
	for _, v := range handshakeVersionsInOrder {
		ok, err := s.checkSeal(in, v)
		if err != nil {
			return HandleMsgResult{}, err
		}
		if !ok {
			continue
		}
		peer, err := s.HandleInitHello(msgs.InitHello{Payload: in.Payload()}, msgs.RespHello{Payload: out.Payload()}, v)
		if err != nil {
			handlerErr = err
			continue
		}
		n, err := s.sealAndCommit(peer, msgs.MsgRespHello, out)
		if err != nil {
			return HandleMsgResult{}, err
		}
		return HandleMsgResult{ExchangedWith: peer, RespLen: n}, nil
	}
	if handlerErr != nil {
		return HandleMsgResult{}, fmt.Errorf("protocol: handling InitHello: %w", handlerErr)
	}
	return HandleMsgResult{}, fmt.Errorf("%w: InitHello", ErrNoValidHash)
}

func (s *CryptoServer) handleMsgRespHello(rx, txBuf []byte) (HandleMsgResult, error) {
	if len(rx) != msgs.RespHelloLen || len(txBuf) < msgs.InitConfLen {
		return HandleMsgResult{}, ErrBufferSize
	}
	in := msgs.Envelope{Buf: rx}
	rh := msgs.RespHello{Payload: in.Payload()}

	var sidi SessionID
	copy(sidi[:], rh.SIDI())
	peer, ok := s.LookupHandshake(sidi)
	if !ok {
		return HandleMsgResult{}, fmt.Errorf("%w: got RespHello for non-existent session %x", ErrNoSuchSession, sidi[:])
	}
	valid, err := s.checkSeal(in, s.peers[peer].Version)
	if err != nil {
		return HandleMsgResult{}, err
	}
	if !valid {
		return HandleMsgResult{}, ErrSealBroken
	}

	out := newEnvelope(txBuf, msgs.InitConfLen)
	if _, err := s.HandleRespHello(rh, msgs.InitConf{Payload: out.Payload()}); err != nil {
		return HandleMsgResult{}, err
	}
	n, err := s.sealAndCommit(peer, msgs.MsgInitConf, out)
	if err != nil {
		return HandleMsgResult{}, err
	}
	s.storeForRetransmission(peer, txBuf[:n])
	return HandleMsgResult{Exchanged: true, ExchangedWith: peer, RespLen: n}, nil
}

func (s *CryptoServer) handleMsgInitConf(rx, txBuf []byte) (HandleMsgResult, error) {
	if len(rx) != msgs.InitConfLen || len(txBuf) < msgs.EmptyDataLen {
		return HandleMsgResult{}, ErrBufferSize
	}
	in := msgs.Envelope{Buf: rx}
	out := newEnvelope(txBuf, msgs.EmptyDataLen)

	// A retransmitted InitConf (the ack was lost) is answered from the cache
	// without redoing the handshake; the biscuit replay check would reject it.
	cachedPeer, cached, err := s.lookupKnownInitConfResponse(in)
	if err != nil {
		return HandleMsgResult{}, err
	}
	if cached != nil {
		ok, err := s.checkSeal(in, s.peers[cachedPeer].Version)
		if err != nil {
			return HandleMsgResult{}, err
		}
		if !ok {
			return HandleMsgResult{}, ErrSealBroken
		}
		copy(out.Buf, cached.response)
		n, err := s.sealAndCommit(cachedPeer, msgs.MsgEmptyData, out)
		if err != nil {
			return HandleMsgResult{}, err
		}
		return HandleMsgResult{ExchangedWith: cachedPeer, RespLen: n}, nil
	}

	var handlerErr error
	for _, v := range handshakeVersionsInOrder {
		ok, err := s.checkSeal(in, v)
		if err != nil {
			return HandleMsgResult{}, err
		}
		if !ok {
			continue
		}
		peer, err := s.HandleInitConf(msgs.InitConf{Payload: in.Payload()}, msgs.EmptyData{Payload: out.Payload()}, v)
		if err != nil {
			handlerErr = err
			continue
		}
		if err := s.insertKnownInitConfResponse(peer, in, out.Buf); err != nil {
			return HandleMsgResult{}, err
		}
		n, err := s.sealAndCommit(peer, msgs.MsgEmptyData, out)
		if err != nil {
			return HandleMsgResult{}, err
		}
		return HandleMsgResult{Exchanged: true, ExchangedWith: peer, RespLen: n}, nil
	}
	if handlerErr != nil {
		return HandleMsgResult{}, fmt.Errorf("protocol: handling InitConf: %w", handlerErr)
	}
	return HandleMsgResult{}, fmt.Errorf("%w: InitConf", ErrNoValidHash)
}

// newEnvelope returns an envelope over the first n bytes of buf, zeroed.
func newEnvelope(buf []byte, n int) msgs.Envelope {
	b := buf[:n:n]
	clear(b)
	return msgs.Envelope{Buf: b}
}

// sealAndCommit sets the message type, then fills the MAC and cookie fields.
// Setting the type here makes it impossible to forget. It returns the
// message length.
func (s *CryptoServer) sealAndCommit(peer PeerPtr, msgType byte, env msgs.Envelope) (int, error) {
	env.SetMsgType(msgType)
	if err := s.sealEnvelope(peer, env); err != nil {
		return 0, err
	}
	return len(env.Buf), nil
}
