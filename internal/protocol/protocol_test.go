package protocol

import (
	"bytes"
	"crypto/rand"
	"errors"
	"sync"
	"testing"

	"golang.org/x/crypto/chacha20poly1305"

	"rosenpass-go/internal/msgs"
)

// aeadSeal is an independent reference for encrypt_and_mix: raw
// ChaCha20-Poly1305 with an all-zero 12-byte nonce and no additional data.
func aeadSeal(key, pt []byte) ([]byte, error) {
	c, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}
	return c.Seal(nil, make([]byte, chacha20poly1305.NonceSize), pt, nil), nil
}

// McEliece key generation is slow, so the static key pairs are shared by all
// tests. Servers copy the keys they are given.
type staticKeyPair struct{ sk, pk []byte }

var (
	keyPairsOnce sync.Once
	keyPairs     [3]staticKeyPair
	keyPairsErr  error
)

func testKeyPair(t testing.TB, i int) staticKeyPair {
	t.Helper()
	keyPairsOnce.Do(func() {
		var wg sync.WaitGroup
		for j := range keyPairs {
			wg.Add(1)
			go func(j int) {
				defer wg.Done()
				kp := staticKeyPair{
					sk: make([]byte, staticKEM.skLen),
					pk: make([]byte, staticKEM.pkLen),
				}
				if err := staticKEM.keygen(kp.pk, kp.sk); err != nil {
					keyPairsErr = err
					return
				}
				keyPairs[j] = kp
			}(j)
		}
		wg.Wait()
	})
	if keyPairsErr != nil {
		t.Fatalf("static keygen: %v", keyPairsErr)
	}
	return keyPairs[i]
}

func newTestServer(t testing.TB, i int) *CryptoServer {
	t.Helper()
	kp := testKeyPair(t, i)
	srv, err := NewCryptoServer(kp.sk, kp.pk)
	if err != nil {
		t.Fatalf("NewCryptoServer: %v", err)
	}
	return srv
}

func randomPSK(t testing.TB) *[KeyLen]byte {
	t.Helper()
	var psk [KeyLen]byte
	if _, err := rand.Read(psk[:]); err != nil {
		t.Fatal(err)
	}
	return &psk
}

// pair is two servers, a (index 0) and b (index 1), configured as peers.
type pair struct {
	a, b       *CryptoServer
	aPeer      PeerPtr // peer of a that refers to b
	bPeer      PeerPtr // peer of b that refers to a
	versionA   Version
	versionB   Version
	txA, txB   []byte
	pskA, pskB *[KeyLen]byte
}

func newPair(t testing.TB, va, vb Version, pskA, pskB *[KeyLen]byte, oskA, oskB OskDomainSeparator) *pair {
	t.Helper()
	a, b := newTestServer(t, 0), newTestServer(t, 1)
	aPeer, err := a.AddPeer(pskA, b.SPKM, va, oskA, nil)
	if err != nil {
		t.Fatalf("a.AddPeer: %v", err)
	}
	bPeer, err := b.AddPeer(pskB, a.SPKM, vb, oskB, nil)
	if err != nil {
		t.Fatalf("b.AddPeer: %v", err)
	}
	return &pair{
		a: a, b: b, aPeer: aPeer, bPeer: bPeer, versionA: va, versionB: vb,
		txA: make([]byte, msgs.MaxMessageLen), txB: make([]byte, msgs.MaxMessageLen),
	}
}

func mustOSK(t testing.TB, s *CryptoServer, peer PeerPtr) [KeyLen]byte {
	t.Helper()
	osk, err := s.OSK(peer)
	if err != nil {
		t.Fatalf("OSK: %v", err)
	}
	return osk
}

func versions() []Version { return []Version{V02, V03} }

// TestHandshakeDirectHandlers drives the four core handlers directly, without
// envelopes, sealing, or HandleMsg.
func TestHandshakeDirectHandlers(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			psk := randomPSK(t)
			p := newPair(t, v, v, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())

			ih := msgs.InitHello{Payload: make([]byte, msgs.InitHelloPayloadLen)}
			rh := msgs.RespHello{Payload: make([]byte, msgs.RespHelloPayloadLen)}
			ic := msgs.InitConf{Payload: make([]byte, msgs.InitConfPayloadLen)}
			rc := msgs.EmptyData{Payload: make([]byte, msgs.EmptyDataPayloadLen)}

			// Initiator: InitHello
			if _, err := p.a.HandleInitiation(p.aPeer, ih); err != nil {
				t.Fatalf("HandleInitiation: %v", err)
			}
			if p.a.Peer(p.aPeer).Handshake == nil {
				t.Fatal("initiator has no handshake after HandleInitiation")
			}

			// Responder: InitHello -> RespHello
			peer, err := p.b.HandleInitHello(ih, rh, v)
			if err != nil {
				t.Fatalf("HandleInitHello: %v", err)
			}
			if peer != p.bPeer {
				t.Fatalf("responder resolved peer %d, want %d", peer, p.bPeer)
			}
			if p.b.Peer(p.bPeer).Session != nil || p.b.Peer(p.bPeer).Handshake != nil {
				t.Fatal("responder must be stateless after InitHello")
			}

			// Initiator: RespHello -> InitConf
			if _, err := p.a.HandleRespHello(rh, ic); err != nil {
				t.Fatalf("HandleRespHello: %v", err)
			}
			if p.a.Peer(p.aPeer).Session == nil {
				t.Fatal("initiator has no session after RespHello")
			}

			// Responder: InitConf -> EmptyData
			if _, err := p.b.HandleInitConf(ic, rc, v); err != nil {
				t.Fatalf("HandleInitConf: %v", err)
			}
			if p.b.Peer(p.bPeer).Session == nil {
				t.Fatal("responder has no session after InitConf")
			}

			// Initiator: EmptyData (needs the envelope for the MAC check)
			env := newEnvelope(make([]byte, msgs.EmptyDataLen), msgs.EmptyDataLen)
			copy(env.Payload(), rc.Payload)
			if _, err := p.b.sealAndCommit(p.bPeer, msgs.MsgEmptyData, env); err != nil {
				t.Fatalf("seal: %v", err)
			}
			if _, err := p.a.HandleRespConf(env); err != nil {
				t.Fatalf("HandleRespConf: %v", err)
			}
			if p.a.Peer(p.aPeer).Handshake != nil {
				t.Fatal("initiator handshake should be gone after RespConf")
			}

			oskA, oskB := mustOSK(t, p.a, p.aPeer), mustOSK(t, p.b, p.bPeer)
			if oskA != oskB {
				t.Fatalf("OSK mismatch:\n a=%x\n b=%x", oskA, oskB)
			}
			if oskA == ([KeyLen]byte{}) {
				t.Fatal("OSK is all zero")
			}
		})
	}
}

// TestHandshakeHandleMsg runs a full handshake over sealed wire messages.
func TestHandshakeHandleMsg(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			psk := randomPSK(t)
			p := newPair(t, v, v, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())

			n, err := p.a.InitiateHandshake(p.aPeer, p.txA)
			if err != nil {
				t.Fatalf("InitiateHandshake: %v", err)
			}
			if n != msgs.InitHelloLen || p.txA[0] != msgs.MsgInitHello {
				t.Fatalf("InitHello: len=%d type=%#x", n, p.txA[0])
			}

			res, err := p.b.HandleMsg(p.txA[:n], p.txB)
			if err != nil {
				t.Fatalf("b.HandleMsg(InitHello): %v", err)
			}
			if res.RespLen != msgs.RespHelloLen || p.txB[0] != msgs.MsgRespHello || res.Exchanged {
				t.Fatalf("RespHello: %+v type=%#x", res, p.txB[0])
			}
			respHello := append([]byte(nil), p.txB[:res.RespLen]...)

			res, err = p.a.HandleMsg(respHello, p.txA)
			if err != nil {
				t.Fatalf("a.HandleMsg(RespHello): %v", err)
			}
			if res.RespLen != msgs.InitConfLen || p.txA[0] != msgs.MsgInitConf || !res.Exchanged || res.ExchangedWith != p.aPeer {
				t.Fatalf("InitConf: %+v type=%#x", res, p.txA[0])
			}
			initConf := append([]byte(nil), p.txA[:res.RespLen]...)

			res, err = p.b.HandleMsg(initConf, p.txB)
			if err != nil {
				t.Fatalf("b.HandleMsg(InitConf): %v", err)
			}
			if res.RespLen != msgs.EmptyDataLen || p.txB[0] != msgs.MsgEmptyData || !res.Exchanged || res.ExchangedWith != p.bPeer {
				t.Fatalf("EmptyData: %+v type=%#x", res, p.txB[0])
			}
			emptyData := append([]byte(nil), p.txB[:res.RespLen]...)

			res, err = p.a.HandleMsg(emptyData, p.txA)
			if err != nil {
				t.Fatalf("a.HandleMsg(EmptyData): %v", err)
			}
			if res.RespLen != 0 {
				t.Fatalf("EmptyData must not be answered, got %d bytes", res.RespLen)
			}
			if p.a.Peer(p.aPeer).Handshake != nil {
				t.Fatal("initiator handshake should be done")
			}

			oskA, oskB := mustOSK(t, p.a, p.aPeer), mustOSK(t, p.b, p.bPeer)
			if oskA != oskB {
				t.Fatalf("OSK mismatch:\n a=%x\n b=%x", oskA, oskB)
			}

			// Replaying the same InitConf (lost ack, retransmission) must
			// return the cached EmptyData without touching the handshake state.
			biscuitUsed := p.b.Peer(p.bPeer).BiscuitUsed
			for i := 0; i < 2; i++ {
				res, err = p.b.HandleMsg(initConf, p.txB)
				if err != nil {
					t.Fatalf("replayed InitConf (%d): %v", i, err)
				}
				if res.RespLen != msgs.EmptyDataLen || p.txB[0] != msgs.MsgEmptyData || res.Exchanged || res.ExchangedWith != p.bPeer {
					t.Fatalf("replayed InitConf (%d): %+v type=%#x", i, res, p.txB[0])
				}
				if !bytes.Equal(p.txB[:res.RespLen], emptyData) {
					t.Fatalf("replayed InitConf (%d): response differs from the original EmptyData", i)
				}
			}
			if p.b.Peer(p.bPeer).BiscuitUsed != biscuitUsed {
				t.Fatal("cached replay changed BiscuitUsed")
			}
			if oskB := mustOSK(t, p.b, p.bPeer); oskB != oskA {
				t.Fatal("cached replay changed the responder OSK")
			}

			// A tampered replay (MAC broken) is not served from the cache.
			tampered := append([]byte(nil), initConf...)
			tampered[len(tampered)-msgs.CookieSize-1] ^= 1
			if _, err := p.b.HandleMsg(tampered, p.txB); err == nil {
				t.Fatal("InitConf with broken MAC was accepted")
			}

			// A second, newer handshake replaces the cache entry. The old
			// InitConf is then a different (older) message and must be
			// rejected by the biscuit replay defence.
			n, err = p.a.InitiateHandshake(p.aPeer, p.txA)
			if err != nil {
				t.Fatalf("InitiateHandshake #2: %v", err)
			}
			res, err = p.b.HandleMsg(p.txA[:n], p.txB)
			if err != nil {
				t.Fatalf("b.HandleMsg(InitHello #2): %v", err)
			}
			res, err = p.a.HandleMsg(p.txB[:res.RespLen], p.txA)
			if err != nil {
				t.Fatalf("a.HandleMsg(RespHello #2): %v", err)
			}
			initConf2 := append([]byte(nil), p.txA[:res.RespLen]...)
			if _, err := p.b.HandleMsg(initConf2, p.txB); err != nil {
				t.Fatalf("b.HandleMsg(InitConf #2): %v", err)
			}
			if _, err := p.b.HandleMsg(initConf, p.txB); err == nil {
				t.Fatal("older InitConf was accepted")
			} else if !errors.Is(err, ErrOutdatedBiscuit) {
				t.Fatalf("older InitConf: unexpected error %v", err)
			}
			// The newer one is still answered from the cache.
			if res, err := p.b.HandleMsg(initConf2, p.txB); err != nil || res.RespLen != msgs.EmptyDataLen {
				t.Fatalf("replayed InitConf #2: %+v, %v", res, err)
			}
		})
	}
}

// TestHandshakeBothDirections checks a second handshake in the opposite
// direction, and a rekey in the original direction, all yield matching OSKs.
func TestHandshakeRoleSwitchAndRekey(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			psk := randomPSK(t)
			p := newPair(t, v, v, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())

			run := func(ini *CryptoServer, iniPeer PeerPtr, res *CryptoServer, resPeer PeerPtr) [KeyLen]byte {
				t.Helper()
				tx1, tx2 := make([]byte, msgs.MaxMessageLen), make([]byte, msgs.MaxMessageLen)
				n, err := ini.InitiateHandshake(iniPeer, tx1)
				if err != nil {
					t.Fatal(err)
				}
				r, err := res.HandleMsg(tx1[:n], tx2)
				if err != nil {
					t.Fatal(err)
				}
				r, err = ini.HandleMsg(tx2[:r.RespLen], tx1)
				if err != nil {
					t.Fatal(err)
				}
				r, err = res.HandleMsg(tx1[:r.RespLen], tx2)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := ini.HandleMsg(tx2[:r.RespLen], tx1); err != nil {
					t.Fatal(err)
				}
				a, b := mustOSK(t, ini, iniPeer), mustOSK(t, res, resPeer)
				if a != b {
					t.Fatalf("OSK mismatch")
				}
				return a
			}

			first := run(p.a, p.aPeer, p.b, p.bPeer)
			second := run(p.b, p.bPeer, p.a, p.aPeer)
			third := run(p.a, p.aPeer, p.b, p.bPeer)
			if first == second || first == third || second == third {
				t.Fatal("fresh handshakes must yield fresh OSKs")
			}
		})
	}
}

func TestHandshakePSKMismatchFails(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			p := newPair(t, v, v, randomPSK(t), randomPSK(t), WireGuardPSKSeparator(), WireGuardPSKSeparator())
			n, err := p.a.InitiateHandshake(p.aPeer, p.txA)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := p.b.HandleMsg(p.txA[:n], p.txB); err == nil {
				t.Fatal("responder accepted InitHello with mismatching PSK")
			}
			if p.b.Peer(p.bPeer).Session != nil {
				t.Fatal("no session may exist after failed handshake")
			}
		})
	}
}

func TestHandshakeVersionMismatchFails(t *testing.T) {
	cases := []struct{ a, b Version }{{V02, V03}, {V03, V02}}
	for _, c := range cases {
		t.Run(c.a.String()+"->"+c.b.String(), func(t *testing.T) {
			psk := randomPSK(t)
			p := newPair(t, c.a, c.b, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
			n, err := p.a.InitiateHandshake(p.aPeer, p.txA)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := p.b.HandleMsg(p.txA[:n], p.txB); err == nil {
				t.Fatal("responder accepted InitHello from a peer with a different version")
			}
		})
	}
}

func TestHandshakeTamperedMessageRejected(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			psk := randomPSK(t)
			p := newPair(t, v, v, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
			n, err := p.a.InitiateHandshake(p.aPeer, p.txA)
			if err != nil {
				t.Fatal(err)
			}
			// Flip a bit inside the MAC-covered region.
			bad := append([]byte(nil), p.txA[:n]...)
			bad[10] ^= 1
			if _, err := p.b.HandleMsg(bad, p.txB); err == nil {
				t.Fatal("tampered InitHello accepted")
			}
			// The untampered message must still work.
			if _, err := p.b.HandleMsg(p.txA[:n], p.txB); err != nil {
				t.Fatalf("valid InitHello rejected: %v", err)
			}
		})
	}
}

func TestOSKDomainSeparator(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			psk := randomPSK(t)
			custom := CustomOSKSeparator("example.org", "my", "label")
			p := newPair(t, v, v, psk, psk, custom, custom)
			doHandshake(t, p)

			oskA, oskB := mustOSK(t, p.a, p.aPeer), mustOSK(t, p.b, p.bPeer)
			if oskA != oskB {
				t.Fatal("OSK mismatch with identical custom separators")
			}
			def, err := p.a.OSKWithDomainSeparator(p.aPeer, WireGuardPSKSeparator())
			if err != nil {
				t.Fatal(err)
			}
			if def == oskA {
				t.Fatal("custom and default separators produced the same OSK")
			}

			// Mismatching separators on the two sides give different OSKs.
			q := newPair(t, v, v, psk, psk, custom, WireGuardPSKSeparator())
			doHandshake(t, q)
			if mustOSK(t, q.a, q.aPeer) == mustOSK(t, q.b, q.bPeer) {
				t.Fatal("different separators must produce different OSKs")
			}
		})
	}
}

func TestOSKWithoutSessionFails(t *testing.T) {
	p := newPair(t, V03, V03, nil, nil, WireGuardPSKSeparator(), WireGuardPSKSeparator())
	if _, err := p.a.OSK(p.aPeer); !errors.Is(err, ErrNoSession) {
		t.Fatalf("OSK without session: got %v, want ErrNoSession", err)
	}
}

// TestV03WireGuardKeyBinding checks that the WireGuard key binding is part of
// the protocol context: matching bindings succeed, mismatching ones fail.
func TestV03WireGuardKeyBinding(t *testing.T) {
	var wgA, wgB, wgC [KeyLen]byte
	for _, k := range []*[KeyLen]byte{&wgA, &wgB, &wgC} {
		if _, err := rand.Read(k[:]); err != nil {
			t.Fatal(err)
		}
	}
	psk := randomPSK(t)

	build := func(bindB *WireGuardKeyBinding) (*pair, error) {
		a, b := newTestServer(t, 0), newTestServer(t, 1)
		ap, err := a.AddPeer(psk, b.SPKM, V03, WireGuardPSKSeparator(), &WireGuardKeyBinding{OurWGPubKey: wgA, PeerWGPubKey: wgB})
		if err != nil {
			return nil, err
		}
		bp, err := b.AddPeer(psk, a.SPKM, V03, WireGuardPSKSeparator(), bindB)
		if err != nil {
			return nil, err
		}
		return &pair{a: a, b: b, aPeer: ap, bPeer: bp, versionA: V03, versionB: V03,
			txA: make([]byte, msgs.MaxMessageLen), txB: make([]byte, msgs.MaxMessageLen)}, nil
	}

	good, err := build(&WireGuardKeyBinding{OurWGPubKey: wgB, PeerWGPubKey: wgA})
	if err != nil {
		t.Fatal(err)
	}
	doHandshake(t, good)
	if mustOSK(t, good.a, good.aPeer) != mustOSK(t, good.b, good.bPeer) {
		t.Fatal("OSK mismatch with matching WireGuard bindings")
	}

	bad, err := build(&WireGuardKeyBinding{OurWGPubKey: wgC, PeerWGPubKey: wgA})
	if err != nil {
		t.Fatal(err)
	}
	n, err := bad.a.InitiateHandshake(bad.aPeer, bad.txA)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bad.b.HandleMsg(bad.txA[:n], bad.txB); err == nil {
		t.Fatal("handshake succeeded with mismatching WireGuard bindings")
	}
}

func TestAddPeerValidation(t *testing.T) {
	srv := newTestServer(t, 0)
	other := testKeyPair(t, 1)

	if _, err := srv.AddPeer(nil, other.pk[:10], V03, WireGuardPSKSeparator(), nil); !errors.Is(err, ErrInvalidKeyLength) {
		t.Fatalf("short key: got %v", err)
	}
	if _, err := srv.AddPeer(nil, other.pk, Version(9), WireGuardPSKSeparator(), nil); !errors.Is(err, ErrUnknownVersion) {
		t.Fatalf("bad version: got %v", err)
	}
	if _, err := srv.AddPeer(nil, other.pk, V03, WireGuardPSKSeparator(), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.AddPeer(nil, other.pk, V03, WireGuardPSKSeparator(), nil); !errors.Is(err, ErrDuplicatePeer) {
		t.Fatalf("duplicate peer: got %v", err)
	}
	// The same key under another version has a different peer ID.
	if _, err := srv.AddPeer(nil, other.pk, V02, WireGuardPSKSeparator(), nil); err != nil {
		t.Fatalf("same key under V02: %v", err)
	}
}

func TestMessageLengthChecks(t *testing.T) {
	p := newPair(t, V03, V03, nil, nil, WireGuardPSKSeparator(), WireGuardPSKSeparator())
	if _, err := p.a.HandleMsg(nil, p.txA); err == nil {
		t.Fatal("empty message accepted")
	}
	if _, err := p.a.HandleMsg([]byte{0x7f, 0, 0, 0}, p.txA); err == nil {
		t.Fatal("unknown message type accepted")
	}
	short := make([]byte, msgs.InitHelloLen-1)
	short[0] = msgs.MsgInitHello
	if _, err := p.a.HandleMsg(short, p.txA); !errors.Is(err, ErrBufferSize) {
		t.Fatalf("short InitHello: got %v", err)
	}
	if _, err := p.a.InitiateHandshake(p.aPeer, make([]byte, 10)); !errors.Is(err, ErrBufferSize) {
		t.Fatalf("small tx buffer: got %v", err)
	}
}

// doHandshake performs a full handshake from p.a to p.b over HandleMsg.
func doHandshake(t testing.TB, p *pair) {
	t.Helper()
	n, err := p.a.InitiateHandshake(p.aPeer, p.txA)
	if err != nil {
		t.Fatalf("InitiateHandshake: %v", err)
	}
	r, err := p.b.HandleMsg(p.txA[:n], p.txB)
	if err != nil {
		t.Fatalf("b: InitHello: %v", err)
	}
	r, err = p.a.HandleMsg(p.txB[:r.RespLen], p.txA)
	if err != nil {
		t.Fatalf("a: RespHello: %v", err)
	}
	r, err = p.b.HandleMsg(p.txA[:r.RespLen], p.txB)
	if err != nil {
		t.Fatalf("b: InitConf: %v", err)
	}
	if _, err := p.a.HandleMsg(p.txB[:r.RespLen], p.txA); err != nil {
		t.Fatalf("a: EmptyData: %v", err)
	}
}

// TestHandshakeStateEncryptDecryptMix checks that two states fed the same
// operations stay in lock step, using the cheap ephemeral KEM only.
func TestHandshakeStateEncryptDecryptMix(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			su, err := suiteFor(v)
			if err != nil {
				t.Fatal(err)
			}
			a, b := newHandshakeState(su), newHandshakeState(su)
			spkr := []byte("responder static public key")
			if err := a.init(spkr); err != nil {
				t.Fatal(err)
			}
			if err := b.init(spkr); err != nil {
				t.Fatal(err)
			}
			if a.ck.Value() != b.ck.Value() {
				t.Fatal("init diverges")
			}

			// encrypt_and_mix / decrypt_and_mix
			pt := []byte("some plaintext of arbitrary length")
			ct := make([]byte, len(pt)+16)
			if err := a.encryptAndMix(ct, pt); err != nil {
				t.Fatal(err)
			}
			got, err := b.decryptAndMix(ct)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, pt) {
				t.Fatalf("decrypted %q, want %q", got, pt)
			}
			if a.ck.Value() != b.ck.Value() {
				t.Fatal("chaining keys diverge after encrypt/decrypt_and_mix")
			}

			// A failed decryption must leave the chaining key untouched.
			before := b.ck.Value()
			bad := append([]byte(nil), ct...)
			bad[0] ^= 1
			if _, err := b.decryptAndMix(bad); err == nil {
				t.Fatal("tampered ciphertext accepted")
			}
			if b.ck.Value() != before {
				t.Fatal("failed decrypt_and_mix modified the chaining key")
			}

			// encaps_and_mix / decaps_and_mix (ephemeral KEM)
			pk := make([]byte, su.kem.pkLen)
			sk := make([]byte, su.kem.skLen)
			if err := su.kem.keygen(pk, sk); err != nil {
				t.Fatal(err)
			}
			kct := make([]byte, su.kem.ctLen)
			if err := a.encapsAndMix(su.kem, kct, pk); err != nil {
				t.Fatal(err)
			}
			if err := b.decapsAndMix(su.kem, sk, pk, kct); err != nil {
				t.Fatal(err)
			}
			if a.ck.Value() != b.ck.Value() {
				t.Fatal("chaining keys diverge after encaps/decaps_and_mix")
			}
		})
	}
}

func TestEncryptAndMixUsesZeroNonceAndHsEncKey(t *testing.T) {
	// encrypt_and_mix(ct, pt) must equal AEAD(key=H(ck, hs_enc), nonce=0, ad="", pt).
	su, err := suiteFor(V03)
	if err != nil {
		t.Fatal(err)
	}
	hs := newHandshakeState(su)
	if err := hs.init([]byte("spkr")); err != nil {
		t.Fatal(err)
	}
	k, err := hs.handshakeKey()
	if err != nil {
		t.Fatal(err)
	}
	ck := hs.ck
	pt := []byte("hello")
	ct := make([]byte, len(pt)+16)
	if err := hs.encryptAndMix(ct, pt); err != nil {
		t.Fatal(err)
	}

	// Independent reconstruction.
	want, err := aeadSeal(k[:], pt)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ct, want) {
		t.Fatalf("ct = %x, want %x", ct, want)
	}
	// The chaining key advanced by exactly one mix of the ciphertext.
	ref := HandshakeState{ck: ck, s: su}
	if err := ref.mix(ct); err != nil {
		t.Fatal(err)
	}
	if ref.ck.Value() != hs.ck.Value() {
		t.Fatal("chaining key is not mix(ct)")
	}
}

func TestBiscuitStoreLoad(t *testing.T) {
	for _, v := range versions() {
		t.Run(v.String(), func(t *testing.T) {
			psk := randomPSK(t)
			p := newPair(t, v, v, psk, psk, WireGuardPSKSeparator(), WireGuardPSKSeparator())
			su, _ := suiteFor(v)

			hs := newHandshakeState(su)
			if err := hs.init(p.b.SPKM); err != nil {
				t.Fatal(err)
			}
			hs.SIDI = SessionID{1, 2, 3, 4}
			hs.SIDR = SessionID{5, 6, 7, 8}
			ckBefore := hs.ck.Value()

			biscuit := make([]byte, msgs.BiscuitCTLen)
			if err := hs.storeBiscuit(p.b, p.bPeer, biscuit); err != nil {
				t.Fatal(err)
			}
			if p.b.biscuitCtr != (BiscuitID{2}) {
				t.Fatalf("biscuit counter = %x, want 02...", p.b.biscuitCtr)
			}

			peer, no, loaded, err := loadBiscuit(p.b, biscuit, hs.SIDI, hs.SIDR, su)
			if err != nil {
				t.Fatal(err)
			}
			if peer != p.bPeer || no != (BiscuitID{1}) {
				t.Fatalf("peer=%d no=%x", peer, no)
			}
			// Both sides mixed the biscuit ciphertext; the loaded state must
			// equal the stored state, and differ from the pre-biscuit state.
			if loaded.ck.Value() != hs.ck.Value() {
				t.Fatal("loaded chaining key differs from stored one")
			}
			if loaded.ck.Value() == ckBefore {
				t.Fatal("biscuit was not mixed into the chaining key")
			}

			// Wrong session IDs (additional data) must be rejected.
			if _, _, _, err := loadBiscuit(p.b, biscuit, hs.SIDR, hs.SIDI, su); err == nil {
				t.Fatal("biscuit accepted with swapped session IDs")
			}
			// Tampering must be rejected.
			bad := append([]byte(nil), biscuit...)
			bad[len(bad)-1] ^= 1
			if _, _, _, err := loadBiscuit(p.b, bad, hs.SIDI, hs.SIDR, su); err == nil {
				t.Fatal("tampered biscuit accepted")
			}
		})
	}
}

func TestBiscuitKeyRotation(t *testing.T) {
	srv := newTestServer(t, 0)
	now := 1.0
	srv.Now = func() float64 { return now }

	k0, err := srv.activeBiscuitKey()
	if err != nil {
		t.Fatal(err)
	}
	created := srv.biscuitKeys[k0].createdAt
	if created != 1.0 {
		t.Fatalf("created at %v, want 1", created)
	}
	if k, _ := srv.activeBiscuitKey(); k != k0 {
		t.Fatal("young key must be reused")
	}

	// After one epoch the key is retired and a fresh key takes over.
	now += BiscuitEpoch + 1
	k1, err := srv.activeBiscuitKey()
	if err != nil {
		t.Fatal(err)
	}
	if k1 == k0 {
		t.Fatal("expected the other key slot after one epoch")
	}
	if srv.biscuitLifecycle(k0) != lifecycleRetired {
		t.Fatalf("old key lifecycle = %v, want retired", srv.biscuitLifecycle(k0))
	}
}

func TestIncrementAndCompareLE(t *testing.T) {
	a := []byte{0xff, 0xff, 0}
	incrementLE(a)
	if !bytes.Equal(a, []byte{0, 0, 1}) {
		t.Fatalf("increment: %x", a)
	}
	if compareLE([]byte{0, 1, 0, 0}, []byte{0, 0, 0, 1}) != -1 {
		t.Fatal("compareLE: expected -1")
	}
	if compareLE([]byte{0, 0, 0, 1}, []byte{0, 1, 0, 0}) != 1 {
		t.Fatal("compareLE: expected 1")
	}
	// Most significant byte (last) decides, regardless of lower bytes.
	if compareLE([]byte{255, 0, 1}, []byte{0, 255, 0}) != 1 || compareLE([]byte{0, 255, 0}, []byte{255, 0, 1}) != -1 {
		t.Fatal("compareLE: wrong order for mixed bytes")
	}
	if compareLE([]byte{1, 0}, []byte{0, 0}) != 1 || compareLE([]byte{0, 0}, []byte{1, 0}) != -1 {
		t.Fatal("compareLE: wrong order for low byte only")
	}
	if compareLE([]byte{7, 7}, []byte{7, 7}) != 0 {
		t.Fatal("compareLE: expected 0")
	}
}

func TestProtocolContextDerivation(t *testing.T) {
	psk := *randomPSK(t)
	spkm, spkt := []byte("spk-mine"), []byte("spk-theirs")

	// V02 uses the PSK directly.
	ctx := ContextFromPSK(psk)
	if ctx.AsInitiator != psk || ctx.AsResponder != psk {
		t.Fatal("ContextFromPSK must use the PSK in both roles")
	}

	// V03 derives role-specific keys from the PSK.
	d, err := DeriveContext(psk, spkm, spkt, nil, V03)
	if err != nil {
		t.Fatal(err)
	}
	if d.AsInitiator == psk || d.AsResponder == psk || d.AsInitiator == d.AsResponder {
		t.Fatal("derived contexts must differ from the PSK and from each other")
	}
	// Derivation is symmetric: the peer sees the roles swapped.
	other, err := DeriveContext(psk, spkt, spkm, nil, V03)
	if err != nil {
		t.Fatal(err)
	}
	if other.AsInitiator != d.AsResponder || other.AsResponder != d.AsInitiator {
		t.Fatal("peer's derived context does not mirror ours")
	}
	// The WireGuard binding changes the result and is mirrored too.
	var wgOurs, wgTheirs [KeyLen]byte
	wgOurs[0], wgTheirs[0] = 1, 2
	w1, err := DeriveContext(psk, spkm, spkt, &WireGuardKeyBinding{OurWGPubKey: wgOurs, PeerWGPubKey: wgTheirs}, V03)
	if err != nil {
		t.Fatal(err)
	}
	w2, err := DeriveContext(psk, spkt, spkm, &WireGuardKeyBinding{OurWGPubKey: wgTheirs, PeerWGPubKey: wgOurs}, V03)
	if err != nil {
		t.Fatal(err)
	}
	if w1.AsInitiator == d.AsInitiator {
		t.Fatal("WireGuard binding did not change the context")
	}
	if w1.AsInitiator != w2.AsResponder || w1.AsResponder != w2.AsInitiator {
		t.Fatal("WireGuard-bound contexts are not mirrored")
	}
}
