package protocol

import (
	"bytes"
	"errors"
	"testing"

	"rosenpass-go/internal/aead"
	"rosenpass-go/internal/hashdomain"
	"rosenpass-go/internal/keyedhash"
	"rosenpass-go/internal/msgs"
)

var testHostID = []byte{0, 0, 0, 1, 0xfe, 0x80, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 0x1f, 0x90, 0, 0, 0, 0}

// refCookieDomain mixes labels into the keyed SHAKE256 / Kyber512 protocol
// string independently of the production helpers.
func refCookieDomain(t *testing.T, label string) hashdomain.Namespace {
	t.Helper()
	d, err := hashdomain.Protocol(keyedhash.KeyedShake256Kind, hashdomain.Kyber512Round3)
	if err != nil {
		t.Fatal(err)
	}
	d, err = d.Mix([]byte(label))
	if err != nil {
		t.Fatal(err)
	}
	return d.Dup()
}

func mixAll(t *testing.T, ns hashdomain.Namespace, parts ...[]byte) []byte {
	t.Helper()
	d, err := ns.Mix(parts[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range parts[1:] {
		if d, err = d.Mix(p); err != nil {
			t.Fatal(err)
		}
	}
	v := d.IntoValue()
	return v[:]
}

func setClock(s *CryptoServer, now *float64) { s.Now = func() float64 { return *now } }

// initHello makes the initiator (a) produce an InitHello.
func initHello(t *testing.T, p *pair) []byte {
	t.Helper()
	n, err := p.a.InitiateHandshake(p.aPeer, p.txA)
	if err != nil {
		t.Fatalf("InitiateHandshake: %v", err)
	}
	if n != msgs.InitHelloLen {
		t.Fatalf("InitHello len %d", n)
	}
	return append([]byte(nil), p.txA[:n]...)
}

func TestCookieReplyLayout(t *testing.T) {
	if msgs.CookieReplyLen != 1092 || msgs.CookieEncryptedLen != 56 || msgs.CookieReplyInnerLen != 64 {
		t.Fatalf("sizes: %d %d %d", msgs.CookieReplyLen, msgs.CookieEncryptedLen, msgs.CookieReplyInnerLen)
	}
}

func TestUnderLoadInitHelloWithoutCookieGetsCookieReply(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			psk := randomPSK(t)
			p := newPair(t, v, v, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
			ih := initHello(t, p)

			res, err := p.b.HandleMsgUnderLoad(ih, p.txB, testHostID)
			if err != nil {
				t.Fatalf("HandleMsgUnderLoad: %v", err)
			}
			if res.RespLen != msgs.CookieReplyLen || res.Exchanged {
				t.Fatalf("result %+v", res)
			}
			cr := p.txB[:res.RespLen]
			if cr[0] != msgs.MsgCookieReply || !bytes.Equal(cr[1:4], []byte{0, 0, 0}) {
				t.Fatalf("header % x", cr[:4])
			}
			sidi := p.a.Peer(p.aPeer).Handshake.Core.SIDI
			if !bytes.Equal(cr[4:8], sidi[:]) {
				t.Fatalf("sid % x != % x", cr[4:8], sidi[:])
			}
			// The responder must not have processed the InitHello.
			if p.b.Peer(p.bPeer).Session != nil {
				t.Fatal("responder processed InitHello")
			}

			// Decrypt independently: key = cookie-key.mix(spkm), AD = rx.mac,
			// plaintext = cookie-value.mix(secret).mix(hostID)[:16].
			key := mixAll(t, refCookieDomain(t, "cookie-key"), p.b.SPKM)
			mac := ih[len(ih)-2*msgs.MACSize : len(ih)-msgs.MACSize]
			ce := cr[8 : 8+56]
			pt, err := aead.DecryptX(key, ce[:24], mac, ce[24:], nil)
			if err != nil {
				t.Fatalf("decrypt cookie: %v", err)
			}
			var want []byte
			ok := false
			for _, c := range p.b.cookieSecrets {
				if c.createdAt < 0 {
					continue
				}
				want = mixAll(t, refCookieDomain(t, "cookie-value"), c.value[:], testHostID)[:16]
				ok = ok || bytes.Equal(pt, want)
			}
			if !ok {
				t.Fatalf("cookie value %x not derived from a server secret", pt)
			}

			// Padding is random: two replies differ.
			cr2 := append([]byte(nil), cr...)
			if _, err := p.b.HandleMsgUnderLoad(ih, p.txB, testHostID); err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(cr2[64:], p.txB[64:msgs.CookieReplyLen]) {
				t.Fatal("padding not random")
			}
		})
	}
}

func TestUnderLoadHandshakeWithCookie(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			psk := randomPSK(t)
			p := newPair(t, v, v, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
			ih := initHello(t, p)

			res, err := p.b.HandleMsgUnderLoad(ih, p.txB, testHostID)
			if err != nil || res.RespLen != msgs.CookieReplyLen {
				t.Fatalf("expected cookie reply: %+v %v", res, err)
			}

			// The initiator applies the reply...
			peer, err := p.a.HandleMsg(p.txB[:res.RespLen], p.txA)
			if err != nil {
				t.Fatalf("initiator HandleMsg(CookieReply): %v", err)
			}
			if peer.RespLen != 0 || peer.Exchanged || peer.ExchangedWith != p.aPeer {
				t.Fatalf("result %+v", peer)
			}
			hs := p.a.Peer(p.aPeer).Handshake
			if !hs.cookieSet {
				t.Fatal("cookie value not stored")
			}
			// ...and wants to retransmit immediately.
			if got := p.a.Poll(); got.Kind != PollSendRetransmission || got.Peer != p.aPeer {
				t.Fatalf("poll after cookie reply: %+v", got)
			}
			n, err := p.a.RetransmitHandshake(p.aPeer, p.txA)
			if err != nil {
				t.Fatal(err)
			}
			re := p.txA[:n]
			if !bytes.Equal(re[:len(re)-msgs.CookieSize], ih[:len(ih)-msgs.CookieSize]) {
				t.Fatal("retransmission differs beyond the cookie")
			}
			wantCookie := mixAll(t, refCookieDomain(t, "cookie"), hs.cookieValue[:], re[:len(re)-msgs.CookieSize])[:16]
			if !bytes.Equal(re[len(re)-msgs.CookieSize:], wantCookie) {
				t.Fatal("cookie field does not match independent computation")
			}

			// The responder now accepts the InitHello even under load.
			res, err = p.b.HandleMsgUnderLoad(re, p.txB, testHostID)
			if err != nil || res.RespLen != msgs.RespHelloLen {
				t.Fatalf("expected RespHello: %+v %v", res, err)
			}
			// RespHello is processed by the initiator; InitConf under load
			// needs no cookie.
			res, err = p.a.HandleMsg(p.txB[:res.RespLen], p.txA)
			if err != nil || res.RespLen != msgs.InitConfLen || !res.Exchanged {
				t.Fatalf("expected InitConf: %+v %v", res, err)
			}
			res, err = p.b.HandleMsgUnderLoad(p.txA[:res.RespLen], p.txB, testHostID)
			if err != nil || res.RespLen != msgs.EmptyDataLen || !res.Exchanged {
				t.Fatalf("expected EmptyData: %+v %v", res, err)
			}
			if _, err := p.a.HandleMsg(p.txB[:res.RespLen], p.txA); err != nil {
				t.Fatal(err)
			}
			if mustOSK(t, p.a, p.aPeer) != mustOSK(t, p.b, p.bPeer) {
				t.Fatal("OSK mismatch")
			}
		})
	}
}

func TestUnderLoadCookieBoundToHost(t *testing.T) {
	psk := randomPSK(t)
	p := newPair(t, V03, V03, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
	ih := initHello(t, p)
	res, _ := p.b.HandleMsgUnderLoad(ih, p.txB, testHostID)
	if _, err := p.a.HandleMsg(p.txB[:res.RespLen], p.txA); err != nil {
		t.Fatal(err)
	}
	n, err := p.a.RetransmitHandshake(p.aPeer, p.txA)
	if err != nil {
		t.Fatal(err)
	}
	other := append([]byte(nil), testHostID...)
	other[len(other)-1] ^= 1
	res, err = p.b.HandleMsgUnderLoad(p.txA[:n], p.txB, other)
	if err != nil || res.RespLen != msgs.CookieReplyLen || p.txB[0] != msgs.MsgCookieReply {
		t.Fatalf("different host must get a cookie reply: %+v %v", res, err)
	}
}

func TestUnderLoadRespHelloAndOthersError(t *testing.T) {
	psk := randomPSK(t)
	p := newPair(t, V03, V03, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
	ih := initHello(t, p)
	res, err := p.b.HandleMsg(ih, p.txB)
	if err != nil {
		t.Fatal(err)
	}
	rh := append([]byte(nil), p.txB[:res.RespLen]...)

	if _, err := p.a.HandleMsgUnderLoad(rh, p.txA, testHostID); !errors.Is(err, ErrNotUnderLoad) {
		t.Fatalf("RespHello under load: got %v, want ErrNotUnderLoad", err)
	}
	for _, typ := range []byte{msgs.MsgRespHello, msgs.MsgEmptyData, msgs.MsgCookieReply, 0x00} {
		if _, err := p.a.HandleMsgUnderLoad([]byte{typ}, p.txA, testHostID); !errors.Is(err, ErrNotUnderLoad) {
			t.Fatalf("type %#x: got %v", typ, err)
		}
	}
	if _, err := p.a.HandleMsgUnderLoad(nil, p.txA, testHostID); err == nil {
		t.Fatal("empty message accepted")
	}
	if _, err := p.b.HandleMsgUnderLoad(ih[:100], p.txB, testHostID); !errors.Is(err, ErrBufferSize) {
		t.Fatalf("short InitHello: %v", err)
	}
}

func TestCookieReplyRejected(t *testing.T) {
	psk := randomPSK(t)
	p := newPair(t, V03, V03, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())

	// No handshake yet.
	bogus := make([]byte, msgs.CookieReplyLen)
	bogus[0] = msgs.MsgCookieReply
	if _, err := p.a.HandleMsg(bogus, p.txA); !errors.Is(err, ErrNoSuchSession) {
		t.Fatalf("got %v", err)
	}

	ih := initHello(t, p)
	res, _ := p.b.HandleMsgUnderLoad(ih, p.txB, testHostID)
	good := append([]byte(nil), p.txB[:res.RespLen]...)

	for _, off := range []int{8, 8 + 24, 8 + 40} { // nonce, ciphertext, tag
		bad := append([]byte(nil), good...)
		bad[off] ^= 1
		if _, err := p.a.HandleMsg(bad, p.txA); err == nil {
			t.Fatalf("tampered cookie reply (offset %d) accepted", off)
		}
	}
	if p.a.Peer(p.aPeer).Handshake.cookieSet {
		t.Fatal("cookie stored from invalid reply")
	}
	if _, err := p.a.HandleMsg(good[:100], p.txA); !errors.Is(err, ErrBufferSize) {
		t.Fatalf("short reply: %v", err)
	}

	// A reply made for a different message (other MAC) is rejected.
	if _, err := p.a.InitiateHandshake(p.aPeer, p.txA); err != nil {
		t.Fatal(err)
	}
	if _, err := p.a.HandleMsg(good, p.txA); err == nil {
		t.Fatal("cookie reply for a displaced handshake accepted")
	}
}

func TestCookieValueExpiry(t *testing.T) {
	psk := randomPSK(t)
	p := newPair(t, V03, V03, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
	now := 1000.0
	setClock(p.a, &now)
	setClock(p.b, &now)

	ih := initHello(t, p)
	res, _ := p.b.HandleMsgUnderLoad(ih, p.txB, testHostID)
	if _, err := p.a.HandleMsg(p.txB[:res.RespLen], p.txA); err != nil {
		t.Fatal(err)
	}
	hs := p.a.Peer(p.aPeer).Handshake
	cv := hs.cookieValue

	now += PeerCookieValueEpoch - 1
	n, _ := p.a.RetransmitHandshake(p.aPeer, p.txA)
	if !hs.cookieSet || hs.cookieValue != cv {
		t.Fatal("fresh cookie value dropped")
	}
	if r, err := p.b.HandleMsgUnderLoad(p.txA[:n], p.txB, testHostID); err != nil || r.RespLen != msgs.RespHelloLen {
		t.Fatalf("fresh cookie not accepted: %+v %v", r, err)
	}

	now += 2
	n, _ = p.a.RetransmitHandshake(p.aPeer, p.txA)
	if hs.cookieSet || hs.cookieValue == cv {
		t.Fatal("stale cookie value kept")
	}
	if r, err := p.b.HandleMsgUnderLoad(p.txA[:n], p.txB, testHostID); err != nil || r.RespLen != msgs.CookieReplyLen {
		t.Fatalf("stale cookie accepted: %+v %v", r, err)
	}
}

func TestCookieSecretRotation(t *testing.T) {
	psk := randomPSK(t)
	p := newPair(t, V03, V03, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
	now := 1000.0
	setClock(p.a, &now)
	setClock(p.b, &now)

	obtain := func() []byte {
		ih := initHello(t, p)
		res, err := p.b.HandleMsgUnderLoad(ih, p.txB, testHostID)
		if err != nil || res.RespLen != msgs.CookieReplyLen {
			t.Fatalf("expected cookie reply: %+v %v", res, err)
		}
		if _, err := p.a.HandleMsg(p.txB[:res.RespLen], p.txA); err != nil {
			t.Fatal(err)
		}
		n, _ := p.a.RetransmitHandshake(p.aPeer, p.txA)
		return append([]byte(nil), p.txA[:n]...)
	}
	accepted := func(msg []byte) bool {
		r, err := p.b.HandleMsgUnderLoad(msg, p.txB, testHostID)
		return err == nil && r.RespLen == msgs.RespHelloLen
	}

	first := obtain()
	// Retired (but not dead) secret still validates.
	now += CookieSecretEpoch + 10
	if !accepted(first) {
		t.Fatal("cookie from retired secret rejected")
	}
	// A new secret becomes active: new cookie differs and is accepted.
	second := obtain()
	if bytes.Equal(first[len(first)-16:], second[len(second)-16:]) {
		t.Fatal("cookie did not change")
	}
	// Both secrets are in use; the first dies after 2 epochs.
	now += 2 * CookieSecretEpoch
	if accepted(first) {
		t.Fatal("cookie from dead secret accepted")
	}
}
