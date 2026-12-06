package appserver

import (
	"context"
	"net/netip"
	"path/filepath"
	"testing"
	"time"

	"rosenpass-go/internal/protocol"
)

func TestEncodeHostID(t *testing.T) {
	// IPv4 is IPv4-mapped; layout: sock u32 | ipv6 | port u16 | scope u32.
	got, err := EncodeHostID(3, netip.MustParseAddrPort("192.0.2.1:8080"))
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{
		0, 0, 0, 3,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 192, 0, 2, 1,
		0x1f, 0x90,
		0, 0, 0, 0,
	}
	if string(got) != string(want) {
		t.Fatalf("v4: got % x\nwant % x", got, want)
	}
	// An unmapped and a mapped spelling of the same address agree.
	mapped, err := EncodeHostID(3, netip.MustParseAddrPort("[::ffff:192.0.2.1]:8080"))
	if err != nil || string(mapped) != string(want) {
		t.Fatal("mapped IPv4 differs")
	}

	got, err = EncodeHostID(1, netip.MustParseAddrPort("[fe80::1%7]:51820"))
	if err != nil {
		t.Fatal(err)
	}
	want = []byte{
		0, 0, 0, 1,
		0xfe, 0x80, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1,
		0xca, 0x6c,
		0, 0, 0, 7,
	}
	if string(got) != string(want) {
		t.Fatalf("v6: got % x\nwant % x", got, want)
	}

	if _, err := EncodeHostID(0, netip.MustParseAddrPort("[fe80::1%no-such-iface-xyz]:1")); err == nil {
		t.Fatal("unknown zone must fail closed")
	}
}

func TestLoadTracker(t *testing.T) {
	now := time.Now()
	var l loadTracker
	l.lastUpdate = now

	// Mostly non-blocking polls: under load once the interval has passed.
	l.nonBlocking, l.blockingPoll = 8, 2
	l.update(now.Add(durationUpdateUnderLoadStatus/2), 0, false)
	if l.underLoad {
		t.Fatal("updated before the interval passed")
	}
	l.update(now.Add(2*durationUpdateUnderLoadStatus), 0, false)
	if !l.underLoad || l.nonBlocking != 0 || l.blockingPoll != 0 {
		t.Fatalf("expected under load and reset: %+v", l)
	}
	// Exactly at the ratio is not under load (strictly greater).
	l.nonBlocking, l.blockingPoll = 1, 1
	l.update(now.Add(4*durationUpdateUnderLoadStatus), 0, false)
	if l.underLoad {
		t.Fatal("ratio 0.5 must not be under load")
	}
	// No polls but pending packets: under load.
	l.update(now.Add(6*durationUpdateUnderLoadStatus), 3, false)
	if !l.underLoad {
		t.Fatal("pending packets without polls must be under load")
	}
	l.update(now.Add(8*durationUpdateUnderLoadStatus), 0, false)
	if l.underLoad {
		t.Fatal("idle server under load")
	}
	// Permanent mode.
	l.update(now, 0, true)
	if !l.underLoad {
		t.Fatal("permanent mode ignored")
	}
}

// TestKeyExchangeUnderLoad runs a full exchange against a responder that is
// permanently under load: the first InitHello carries no valid cookie, so
// the exchange only completes through the CookieReply round trip.
func TestKeyExchangeUnderLoad(t *testing.T) {
	ks := testKeys(t)
	for _, v := range []protocol.Version{protocol.V02, protocol.V03} {
		t.Run(v.String(), func(t *testing.T) {
			a := newNode(t, ks[0])

			outB := &syncBuffer{}
			bSrv, err := New(Options{
				SecretKey:            ks[1].sk,
				PublicKey:            ks[1].pk,
				Listen:               []netip.AddrPort{loopback(0)},
				Verbose:              true,
				Stdout:               outB,
				EnableDoSPermanently: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(bSrv.Close)
			b := &node{srv: bSrv, out: outB, outKey: filepath.Join(t.TempDir(), "key_out"), done: make(chan error, 1)}

			bAddr := loopback(b.srv.Addrs()[0].Port())
			peerA := PeerConfig{PublicKey: ks[1].pk, Outfile: a.outKey, Endpoint: bAddr.String(), Version: v}
			peerB := PeerConfig{PublicKey: ks[0].pk, Outfile: b.outKey, Version: v}
			if v == protocol.V03 {
				wgA, wgB := [32]byte{7}, [32]byte{9}
				peerA.WGBinding = &protocol.WireGuardKeyBinding{OurWGPubKey: wgA, PeerWGPubKey: wgB}
				peerB.WGBinding = &protocol.WireGuardKeyBinding{OurWGPubKey: wgB, PeerWGPubKey: wgA}
			}
			if _, err := a.srv.AddPeer(peerA); err != nil {
				t.Fatal(err)
			}
			if _, err := b.srv.AddPeer(peerB); err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			b.start(ctx)
			a.start(ctx)

			waitEqualKeys(t, a.outKey, b.outKey, "", 20*time.Second)
		})
	}
}
