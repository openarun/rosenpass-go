package appserver

import (
	"bytes"
	"context"
	"encoding/base64"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"rosenpass-go/internal/broker"
	"rosenpass-go/internal/keyfile"
	"rosenpass-go/internal/protocol"
)

// McEliece key generation is slow-ish; share the key pairs between tests.
type keyPair struct{ sk, pk []byte }

var (
	keysOnce sync.Once
	keys     [2]keyPair
	keysErr  error
)

func testKeys(t *testing.T) [2]keyPair {
	t.Helper()
	keysOnce.Do(func() {
		for i := range keys {
			keys[i].sk, keys[i].pk, keysErr = keyfile.GenerateKeypair()
			if keysErr != nil {
				return
			}
		}
	})
	if keysErr != nil {
		t.Fatal(keysErr)
	}
	return keys
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

type recordingBroker struct {
	mu   sync.Mutex
	cfgs []broker.PeerConfig
	psks [][broker.KeyLen]byte
}

func (r *recordingBroker) SetPSK(cfg broker.PeerConfig, psk *[broker.KeyLen]byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cfgs = append(r.cfgs, cfg)
	r.psks = append(r.psks, *psk)
	return nil
}

func (r *recordingBroker) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.psks)
}

type node struct {
	srv    *Server
	out    *syncBuffer
	outKey string
	done   chan error
}

func loopback(port uint16) netip.AddrPort {
	return netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), port)
}

// newNode creates a server on an ephemeral localhost port. The peer is added
// later because it needs the other node's address.
func newNode(t *testing.T, kp keyPair) *node {
	t.Helper()
	out := &syncBuffer{}
	srv, err := New(Options{
		SecretKey: kp.sk,
		PublicKey: kp.pk,
		Listen:    []netip.AddrPort{loopback(0)},
		Verbose:   true,
		Stdout:    out,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	return &node{srv: srv, out: out, outKey: filepath.Join(t.TempDir(), "key_out"), done: make(chan error, 1)}
}

func (n *node) start(ctx context.Context) {
	go func() { n.done <- n.srv.Run(ctx) }()
}

func readKey(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

// waitEqualKeys waits until both files hold the same, valid base64 key that
// differs from notKey.
func waitEqualKeys(t *testing.T, a, b, notKey string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		ka, kb := readKey(a), readKey(b)
		if ka != "" && ka == kb && ka != notKey {
			raw, err := base64.StdEncoding.DecodeString(ka)
			if err != nil || len(raw) != 32 {
				t.Fatalf("key file content %q is not a base64 32-byte key", ka)
			}
			return ka
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("no matching keys within %v:\n  a=%q\n  b=%q", timeout, readKey(a), readKey(b))
	return ""
}

func TestKeyExchange(t *testing.T) {
	ks := testKeys(t)
	cases := []struct {
		name    string
		version protocol.Version
		psk     bool
	}{
		{"V02", protocol.V02, false},
		{"V03", protocol.V03, false},
		{"V02 with psk", protocol.V02, true},
		{"V03 with psk", protocol.V03, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, b := newNode(t, ks[0]), newNode(t, ks[1])
			bAddr := loopback(b.srv.Addrs()[0].Port())

			var psk *[32]byte
			if tc.psk {
				psk = &[32]byte{1, 2, 3, 4, 5}
			}
			wgBroker := &recordingBroker{}
			wgPeer := [32]byte{9, 9, 9}
			ourWG := [32]byte{7, 7, 7}

			peerA := PeerConfig{PSK: psk, PublicKey: ks[1].pk, Outfile: a.outKey, Endpoint: bAddr.String(), Version: tc.version}
			if tc.version == protocol.V03 {
				peerA.WGBinding = &protocol.WireGuardKeyBinding{OurWGPubKey: ourWG, PeerWGPubKey: wgPeer}
			}
			peerA.Broker = &BrokerPeer{Broker: wgBroker, Config: broker.PeerConfig{Interface: "wg0", PeerID: wgPeer, ExtraParams: []string{"allowed-ips", "10.0.0.2/32"}}}
			peerB := PeerConfig{PSK: psk, PublicKey: ks[0].pk, Outfile: b.outKey, Version: tc.version}
			if tc.version == protocol.V03 {
				peerB.WGBinding = &protocol.WireGuardKeyBinding{OurWGPubKey: wgPeer, PeerWGPubKey: ourWG}
			}
			if _, err := a.srv.AddPeer(peerA); err != nil {
				t.Fatal(err)
			}
			if _, err := b.srv.AddPeer(peerB); err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithCancel(context.Background())
			b.start(ctx)
			a.start(ctx)

			key := waitEqualKeys(t, a.outKey, b.outKey, "", 20*time.Second)

			// The notification lines identify the peers and the file.
			pidA, _ := a.srv.Crypto().Peer(0).PIDT() // id of B, as seen by A
			pidB, _ := b.srv.Crypto().Peer(0).PIDT() // id of A, as seen by B
			wantA := regexp.MustCompile(`(?m)^output-key peer ` + regexp.QuoteMeta(base64.StdEncoding.EncodeToString(pidA[:])) +
				` key-file "` + regexp.QuoteMeta(a.outKey) + `" exchanged$`)
			wantB := regexp.MustCompile(`(?m)^output-key peer ` + regexp.QuoteMeta(base64.StdEncoding.EncodeToString(pidB[:])) +
				` key-file "` + regexp.QuoteMeta(b.outKey) + `" exchanged$`)
			deadline := time.Now().Add(5 * time.Second)
			for (!wantA.MatchString(a.out.String()) || !wantB.MatchString(b.out.String())) && time.Now().Before(deadline) {
				time.Sleep(20 * time.Millisecond)
			}
			if !wantA.MatchString(a.out.String()) {
				t.Errorf("A stdout = %q", a.out.String())
			}
			if !wantB.MatchString(b.out.String()) {
				t.Errorf("B stdout = %q", b.out.String())
			}

			// The broker received the same key.
			if wgBroker.count() == 0 {
				t.Fatal("broker was not called")
			}
			wgBroker.mu.Lock()
			if got := base64.StdEncoding.EncodeToString(wgBroker.psks[0][:]); got != key {
				t.Errorf("broker psk = %s, want %s", got, key)
			}
			if c := wgBroker.cfgs[0]; c.Interface != "wg0" || c.PeerID != wgPeer || strings.Join(c.ExtraParams, " ") != "allowed-ips 10.0.0.2/32" {
				t.Errorf("broker cfg = %+v", c)
			}
			wgBroker.mu.Unlock()

			cancel()
			for _, n := range []*node{a, b} {
				select {
				case err := <-n.done:
					if err != nil {
						t.Errorf("Run: %v", err)
					}
				case <-time.After(5 * time.Second):
					t.Fatal("Run did not return after cancel")
				}
			}
		})
	}
}

func TestPSKMismatchNoKey(t *testing.T) {
	ks := testKeys(t)
	a, b := newNode(t, ks[0]), newNode(t, ks[1])
	bAddr := loopback(b.srv.Addrs()[0].Port())
	if _, err := a.srv.AddPeer(PeerConfig{PSK: &[32]byte{1}, PublicKey: ks[1].pk, Outfile: a.outKey, Endpoint: bAddr.String()}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.srv.AddPeer(PeerConfig{PSK: &[32]byte{2}, PublicKey: ks[0].pk, Outfile: b.outKey}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b.start(ctx)
	a.start(ctx)
	time.Sleep(1500 * time.Millisecond) // several retransmissions
	if readKey(a.outKey) != "" || readKey(b.outKey) != "" {
		t.Fatal("keys exchanged despite different pre-shared keys")
	}
}

// shiftClock is a protocol clock that can be moved forward by the test.
type shiftClock struct {
	start  time.Time
	offset atomic.Int64 // nanoseconds
}

func newShiftClock() *shiftClock { return &shiftClock{start: time.Now()} }

func (c *shiftClock) now() float64 {
	return (time.Since(c.start) + time.Duration(c.offset.Load())).Seconds()
}

func (c *shiftClock) advance(d time.Duration) { c.offset.Add(int64(d)) }

// wake makes the event loop of n re-evaluate its timers by sending it a
// datagram it will reject.
func wake(t *testing.T, n *node) {
	t.Helper()
	c, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(loopback(n.srv.Addrs()[0].Port())))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Write([]byte{0xff}); err != nil {
		t.Fatal(err)
	}
}

// TestRekeyAndStale moves the protocol clocks forward instead of waiting for
// the real REKEY_AFTER_TIME / REJECT_AFTER_TIME.
func TestRekeyAndStale(t *testing.T) {
	ks := testKeys(t)
	a, b := newNode(t, ks[0]), newNode(t, ks[1])
	bAddr := loopback(b.srv.Addrs()[0].Port())

	clkA, clkB := newShiftClock(), newShiftClock()
	a.srv.Crypto().Now, b.srv.Crypto().Now = clkA.now, clkB.now

	if _, err := a.srv.AddPeer(PeerConfig{PublicKey: ks[1].pk, Outfile: a.outKey, Endpoint: bAddr.String(), Version: protocol.V03}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.srv.AddPeer(PeerConfig{PublicKey: ks[0].pk, Outfile: b.outKey, Version: protocol.V03}); err != nil {
		t.Fatal(err)
	}
	ctxA, cancelA := context.WithCancel(context.Background())
	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelA()
	defer cancelB()
	b.start(ctxB)
	a.start(ctxA)

	k1 := waitEqualKeys(t, a.outKey, b.outKey, "", 20*time.Second)

	// A was the initiator, so after REKEY_AFTER_TIME_INITIATOR it starts a new
	// handshake. B has no endpoint configured and, as in rosenpass-rs, only
	// ever responds.
	clkA.advance(time.Duration((protocol.RekeyAfterTimeInitiator + 1) * float64(time.Second)))
	wake(t, a)
	k2 := waitEqualKeys(t, a.outKey, b.outKey, k1, 20*time.Second)
	if strings.Count(a.out.String(), "exchanged") < 2 || strings.Count(b.out.String(), "exchanged") < 2 {
		t.Fatalf("expected two exchanged lines on A and B, got %q / %q", a.out.String(), b.out.String())
	}

	// B goes away; once A's session is past REJECT_AFTER_TIME its key is
	// replaced by a random one and reported as stale.
	cancelB()
	if err := <-b.done; err != nil {
		t.Fatal(err)
	}
	clkA.advance(time.Duration((protocol.RejectAfterTime + 1) * float64(time.Second)))
	wake(t, a)
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(a.out.String(), `" stale`) && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(a.out.String(), `key-file "`+a.outKey+`" stale`) {
		t.Fatalf("no stale line on A: %q", a.out.String())
	}
	stale := readKey(a.outKey)
	if stale == k2 || stale == "" {
		t.Fatalf("outfile still holds the old key: %q", stale)
	}
	if raw, err := base64.StdEncoding.DecodeString(stale); err != nil || len(raw) != 32 {
		t.Fatalf("stale key is not base64 of 32 bytes: %q", stale)
	}
	if _, err := a.srv.Crypto().OSK(0); err == nil {
		t.Fatal("session still exists after stale")
	}
}
