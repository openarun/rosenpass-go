//go:build unix

package appserver

import (
	"context"
	"encoding/base64"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"rosenpass-go/internal/api"
	"rosenpass-go/internal/broker"
	"rosenpass-go/internal/config"
	"rosenpass-go/internal/framing"
	"rosenpass-go/internal/protocol"
)

// socketPairFDs returns a unix stream socket pair: the descriptor to hand to
// the server (it claims and closes it) and our end as a connection.
func socketPairFDs(t *testing.T) (serverFD int, ours *net.UnixConn) {
	t.Helper()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	f := os.NewFile(uintptr(fds[0]), "ours")
	defer f.Close()
	c, err := net.FileConn(f)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return fds[1], c.(*net.UnixConn)
}

// newAPINode creates a server that listens on an ephemeral localhost port and
// has one API connection, which is returned as client. kp may be nil.
func newAPINode(t *testing.T, kp *keyPair, swap *broker.Swappable) (n *node, client *api.Client) {
	t.Helper()
	fd, ours := socketPairFDs(t)
	out := &syncBuffer{}
	opts := Options{
		Listen:  []netip.AddrPort{loopback(0)},
		Verbose: true,
		Stdout:  out,
		API:     config.API{StreamFD: []int{fd}},
		Broker:  swap,
	}
	if kp != nil {
		opts.SecretKey, opts.PublicKey = kp.sk, kp.pk
	}
	srv, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	client = api.NewClient(ours)
	return &node{srv: srv, out: out, outKey: filepath.Join(t.TempDir(), "key_out"), done: make(chan error, 1)}, client
}

func (n *node) stop(t *testing.T, cancel context.CancelFunc) {
	t.Helper()
	cancel()
	select {
	case err := <-n.done:
		if err != nil {
			t.Errorf("Run: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

func tempKeyFile(t *testing.T, content []byte) *os.File {
	t.Helper()
	p := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(p, content, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// Without keys the server idles, still answers the API, and starts exchanging
// keys once SupplyKeypair arrived.
func TestSupplyKeypairViaAPI(t *testing.T) {
	ks := testKeys(t)

	a, client := newAPINode(t, nil, nil)
	if a.srv.Crypto() != nil {
		t.Fatal("crypto server exists before a keypair was supplied")
	}
	b := newNode(t, ks[1])

	// A knows B's address, so it initiates as soon as it has keys.
	bAddr := loopback(b.srv.Addrs()[0].Port())
	if _, err := a.srv.AddPeer(PeerConfig{PublicKey: ks[1].pk, Outfile: a.outKey, Endpoint: bAddr.String(), Version: protocol.V02}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.srv.AddPeer(PeerConfig{PublicKey: ks[0].pk, Outfile: b.outKey, Version: protocol.V02}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.start(ctx)
	b.start(ctx)

	// Ping works while there are no keys.
	var echo [api.PingEchoLen]byte
	echo[3] = 42
	if got, err := client.Ping(echo); err != nil || got != echo {
		t.Fatalf("ping: %v", err)
	}

	// Nothing is exchanged without keys.
	time.Sleep(500 * time.Millisecond)
	if readKey(a.outKey) != "" || readKey(b.outKey) != "" {
		t.Fatal("a key was exchanged before the keypair was supplied")
	}

	// Wrong size: rejected, and the server keeps waiting.
	if err := client.SupplyKeypair(tempKeyFile(t, []byte("short")), tempKeyFile(t, []byte("short"))); err == nil {
		t.Fatal("keypair of the wrong size accepted")
	}

	if err := client.SupplyKeypair(tempKeyFile(t, ks[0].sk), tempKeyFile(t, ks[0].pk)); err != nil {
		t.Fatal(err)
	}
	waitEqualKeys(t, a.outKey, b.outKey, "", 30*time.Second)

	// A second keypair is refused.
	err := client.SupplyKeypair(tempKeyFile(t, ks[0].sk), tempKeyFile(t, ks[0].pk))
	if err == nil || err.Error() != "Server already has a keypair" {
		t.Fatalf("second SupplyKeypair: %v", err)
	}

	a.stop(t, cancel)
}

// A UDP socket handed in through the API is used for key exchanges.
func TestAddListenSocketViaAPI(t *testing.T) {
	ks := testKeys(t)

	a, client := newAPINode(t, &ks[0], nil)
	b := newNode(t, ks[1])

	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	f, err := udp.File()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	newAddr := udp.LocalAddr().(*net.UDPAddr).AddrPort()

	// B only knows the new socket of A.
	if _, err := a.srv.AddPeer(PeerConfig{PublicKey: ks[1].pk, Outfile: a.outKey, Version: protocol.V02}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.srv.AddPeer(PeerConfig{PublicKey: ks[0].pk, Outfile: b.outKey, Endpoint: newAddr.String(), Version: protocol.V02}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.start(ctx)
	b.start(ctx)

	if err := client.AddListenSocket(f); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ad := range a.srv.Addrs() {
		found = found || ad == newAddr
	}
	if !found {
		t.Fatalf("addresses %v do not contain the supplied socket %v", a.srv.Addrs(), newAddr)
	}

	waitEqualKeys(t, a.outKey, b.outKey, "", 30*time.Second)
	a.stop(t, cancel)
}

// A broker socket handed in through the API receives the exchanged keys with
// the framing of the PSK broker protocol.
func TestAddPskBrokerViaAPI(t *testing.T) {
	ks := testKeys(t)

	initial := &recordingBroker{}
	swap := broker.NewSwappable(initial)
	a, client := newAPINode(t, &ks[0], swap)
	b := newNode(t, ks[1])

	wgPeer := [32]byte{4, 3, 2, 1}
	bAddr := loopback(b.srv.Addrs()[0].Port())
	if _, err := a.srv.AddPeer(PeerConfig{
		PublicKey: ks[1].pk, Outfile: a.outKey, Endpoint: bAddr.String(), Version: protocol.V02,
		Broker: &BrokerPeer{Broker: swap, Config: broker.PeerConfig{Interface: "wg-api", PeerID: wgPeer}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.srv.AddPeer(PeerConfig{PublicKey: ks[0].pk, Outfile: b.outKey, Version: protocol.V02}); err != nil {
		t.Fatal(err)
	}

	// The broker end of a socket pair; the other end goes to the server.
	brokerSide, theirs := func() (*net.UnixConn, *os.File) {
		fd, ours := socketPairFDs(t)
		return ours, os.NewFile(uintptr(fd), "broker-fd")
	}()
	defer theirs.Close()
	if err := client.AddPskBroker(theirs); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.start(ctx)
	b.start(ctx)

	brokerSide.SetReadDeadline(time.Now().Add(30 * time.Second))
	msg, err := framing.Read(brokerSide, broker.SetPskRequestLen)
	if err != nil {
		t.Fatal(err)
	}
	cfg, psk, err := broker.DecodeSetPskRequest(msg)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Interface != "wg-api" || cfg.PeerID != wgPeer {
		t.Fatalf("broker request for %+v", cfg)
	}
	key := waitEqualKeys(t, a.outKey, b.outKey, "", 30*time.Second)
	if got := base64.StdEncoding.EncodeToString(psk[:]); got != key {
		t.Fatalf("psk sent to the broker %s differs from the exchanged key %s", got, key)
	}
	if initial.count() != 0 {
		t.Fatal("the replaced broker was used")
	}
	a.stop(t, cancel)
}

func TestNewWithoutKeysNeedsAPI(t *testing.T) {
	if _, err := New(Options{Listen: []netip.AddrPort{loopback(0)}}); err == nil {
		t.Fatal("New accepted missing keys without an API")
	}
}
