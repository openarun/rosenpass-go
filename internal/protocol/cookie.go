package protocol

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"sync"

	"rosenpass-go/internal/aead"
	"rosenpass-go/internal/hashdomain"
	"rosenpass-go/internal/keyedhash"
	"rosenpass-go/internal/msgs"
)

// Cookie DoS mitigation, matching the Rust implementation built with the
// experiment_cookie_dos_mitigation feature (handle_msg_under_load,
// handle_cookie_reply, seal_cookie).

const (
	// CookieSecretLen is the length of the server secrets cookie values are
	// derived from.
	CookieSecretLen = msgs.MACSize
)

// cookieDomainSet holds the hash domains of the cookie mechanism. Like the
// Rust implementation, they are always keyed SHAKE256 with the Kyber512
// protocol string, regardless of the peer's protocol version.
type cookieDomainSet struct {
	cookie, cookieValue, cookieKey hashdomain.Namespace
}

var (
	cookieDomainsOnce sync.Once
	cookieDomainsVal  cookieDomainSet
	cookieDomainsErr  error
)

func cookieDomains() (*cookieDomainSet, error) {
	cookieDomainsOnce.Do(func() {
		k, e := keyedhash.KeyedShake256Kind, hashdomain.Kyber512Round3
		if cookieDomainsVal.cookie, cookieDomainsErr = hashdomain.Cookie(k, e); cookieDomainsErr != nil {
			return
		}
		if cookieDomainsVal.cookieValue, cookieDomainsErr = hashdomain.CookieValue(k, e); cookieDomainsErr != nil {
			return
		}
		cookieDomainsVal.cookieKey, cookieDomainsErr = hashdomain.CookieKey(k, e)
	})
	if cookieDomainsErr != nil {
		return nil, cookieDomainsErr
	}
	return &cookieDomainsVal, nil
}

// cookieKeyFor derives the XChaCha20-Poly1305 key protecting cookie values
// for the party owning static public key spk.
func cookieKeyFor(doms *cookieDomainSet, spk []byte) ([KeyLen]byte, error) {
	d, err := doms.cookieKey.Mix(spk)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	return d.IntoValue(), nil
}

// HandleMsgUnderLoad processes a message while the server is under load.
// hostID identifies the sender (e.g. its encoded socket address, see
// appserver.EncodeHostID) and is bound into the cookie value.
//
// InitConf messages are processed as usual. InitHello messages are processed
// only if they carry a valid cookie; otherwise a CookieReply with a cookie
// value for the sender is written to tx. All other messages are rejected.
func (s *CryptoServer) HandleMsgUnderLoad(rx, tx, hostID []byte) (HandleMsgResult, error) {
	if len(rx) == 0 {
		return HandleMsgResult{}, errEmptyMsg
	}
	switch rx[0] {
	case msgs.MsgInitConf:
		return s.HandleMsg(rx, tx)
	case msgs.MsgInitHello:
	default:
		return HandleMsgResult{}, fmt.Errorf("%w: type 0x%02x", ErrNotUnderLoad, rx[0])
	}
	if len(rx) != msgs.InitHelloLen || len(tx) < msgs.CookieReplyLen {
		return HandleMsgResult{}, ErrBufferSize
	}
	in := msgs.Envelope{Buf: rx}

	doms, err := cookieDomains()
	if err != nil {
		return HandleMsgResult{}, err
	}
	secrets, err := s.activeOrRetiredCookieSecrets()
	if err != nil {
		return HandleMsgResult{}, err
	}

	var activeValue [msgs.CookieSize]byte
	haveActive := false
	for _, idx := range secrets {
		if idx < 0 {
			break
		}
		d, err := doms.cookieValue.Mix(s.cookieSecrets[idx].value[:])
		if err != nil {
			return HandleMsgResult{}, err
		}
		d, err = d.Mix(hostID)
		if err != nil {
			return HandleMsgResult{}, err
		}
		v := d.IntoValue()
		var cookieValue [msgs.CookieSize]byte
		copy(cookieValue[:], v[:msgs.CookieSize])

		// The most recent secret yields the active cookie value.
		if !haveActive {
			activeValue = cookieValue
			haveActive = true
		}

		e, err := doms.cookie.Mix(cookieValue[:])
		if err != nil {
			return HandleMsgResult{}, err
		}
		e, err = e.Mix(rx[:len(rx)-msgs.CookieSize])
		if err != nil {
			return HandleMsgResult{}, err
		}
		expected := e.IntoValue()
		if subtle.ConstantTimeCompare(in.Cookie(), expected[:msgs.CookieSize]) == 1 {
			return s.HandleMsg(rx, tx)
		}
	}
	if !haveActive {
		return HandleMsgResult{}, errNoActiveCookie
	}

	// Invalid or missing cookie: answer with a cookie reply.
	key, err := cookieKeyFor(doms, s.SPKM)
	if err != nil {
		return HandleMsgResult{}, err
	}
	out := msgs.CookieReply{Buf: tx[:msgs.CookieReplyLen:msgs.CookieReplyLen]}
	clear(out.Buf[:msgs.CookieReplyInnerLen])
	out.SetMsgType(msgs.MsgCookieReply)
	copy(out.SID(), msgs.InitHello{Payload: in.Payload()}.SIDI())

	var nonce [aead.XNonceLen]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return HandleMsgResult{}, err
	}
	ct, err := aead.EncryptX(key[:], nonce[:], in.MAC(), activeValue[:], nil)
	if err != nil {
		return HandleMsgResult{}, err
	}
	ce := out.CookieEncrypted()
	copy(ce, nonce[:])
	copy(ce[aead.XNonceLen:], ct)
	// Pad to the size of an InitHello, so the reply cannot amplify.
	if _, err := rand.Read(out.Padding()); err != nil {
		return HandleMsgResult{}, err
	}
	return HandleMsgResult{RespLen: msgs.CookieReplyLen}, nil
}

// HandleCookieReply processes a CookieReply on the initiator: it decrypts the
// cookie value into the ongoing handshake and schedules an immediate
// retransmission of the last handshake message, which will carry the cookie.
func (s *CryptoServer) HandleCookieReply(rx []byte) (PeerPtr, error) {
	if len(rx) != msgs.CookieReplyLen {
		return 0, ErrBufferSize
	}
	cr := msgs.CookieReply{Buf: rx}

	var sid SessionID
	copy(sid[:], cr.SID())
	peer, ok := s.LookupHandshake(sid)
	if !ok {
		return 0, fmt.Errorf("%w: got CookieReply for non-existent handshake %x", ErrNoSuchSession, sid[:])
	}
	p := s.peers[peer]
	hs := p.Handshake

	// The cookie is bound to the MAC of the last message we sent.
	var mac []byte
	switch {
	case len(hs.txMsg) == msgs.InitHelloLen && hs.txMsg[0] == msgs.MsgInitHello,
		len(hs.txMsg) == msgs.InitConfLen && hs.txMsg[0] == msgs.MsgInitConf:
		mac = msgs.Envelope{Buf: hs.txMsg}.MAC()
	default:
		return 0, fmt.Errorf("%w: session %x", ErrNoCookieTx, sid[:])
	}

	doms, err := cookieDomains()
	if err != nil {
		return 0, err
	}
	key, err := cookieKeyFor(doms, p.SPKT)
	if err != nil {
		return 0, err
	}
	ce := cr.CookieEncrypted()
	pt, err := aead.DecryptX(key[:], ce[:aead.XNonceLen], mac, ce[aead.XNonceLen:], nil)
	if err != nil {
		return 0, fmt.Errorf("protocol: decrypting cookie reply: %w", err)
	}
	if len(pt) != cookieValueLen {
		return 0, ErrBufferSize
	}
	copy(hs.cookieValue[:], pt)
	hs.cookieSet = true
	hs.cookieSetAt = s.Now()

	// Immediately retransmit on receiving a cookie reply.
	hs.txRetryAt = s.Now()
	hs.txCount++
	return peer, nil
}
