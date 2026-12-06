package broker

import (
	"bytes"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"rosenpass-go/internal/framing"
)

type recordingBroker struct {
	mu   sync.Mutex
	cfgs []PeerConfig
	psks [][KeyLen]byte
	err  error
}

func (r *recordingBroker) SetPSK(cfg PeerConfig, psk *[KeyLen]byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cfgs = append(r.cfgs, cfg)
	r.psks = append(r.psks, *psk)
	return r.err
}

// TestClientSetPskFraming checks the bytes the client puts on the socket:
// u64-LE length 324, then the request message.
func TestClientSetPskFraming(t *testing.T) {
	ours, theirs := net.Pipe()
	defer theirs.Close()
	c := NewClient(ours)
	defer c.Close()
	results := make(chan error, 1)
	c.OnResult = func(err error) { results <- err }

	var psk, peer [KeyLen]byte
	for i := range psk {
		psk[i] = byte(i + 1)
		peer[i] = byte(0x80 + i)
	}

	// The broker side: read raw bytes, answer with raw bytes.
	raw := make(chan []byte, 1)
	go func() {
		buf := make([]byte, 8+324)
		if _, err := io.ReadFull(theirs, buf); err != nil {
			raw <- nil
			return
		}
		raw <- buf
		theirs.Write([]byte{5, 0, 0, 0, 0, 0, 0, 0, 0x01, 0, 0, 0, ReturnNoSuchPeer})
	}()

	if err := c.SetPSK(PeerConfig{Interface: "wg-test", PeerID: peer, ExtraParams: []string{"persistent-keepalive", "25"}}, &psk); err != nil {
		t.Fatal(err)
	}

	got := <-raw
	var want []byte
	want = append(want, 0x44, 0x01, 0, 0, 0, 0, 0, 0) // 324 = 0x144
	want = append(want, 0x01, 0, 0, 0)
	want = append(want, psk[:]...)
	want = append(want, peer[:]...)
	want = append(want, 7)
	want = append(want, "wg-test"...)
	want = append(want, make([]byte, 255-7)...)
	if !bytes.Equal(got, want) {
		t.Fatalf("bytes on the wire\n%x\nwant\n%x", got, want)
	}

	select {
	case err := <-results:
		if !errors.Is(err, ErrNoSuchPeer) {
			t.Fatalf("result = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no response processed")
	}
}

func TestClientRejectsLongInterface(t *testing.T) {
	ours, theirs := net.Pipe()
	defer theirs.Close()
	c := NewClient(ours)
	defer c.Close()
	var psk [KeyLen]byte
	if err := c.SetPSK(PeerConfig{Interface: string(bytes.Repeat([]byte{'x'}, 256))}, &psk); err == nil {
		t.Fatal("expected error")
	}
}

// TestClientServerEndToEnd connects Client to Server over a socket.
func TestClientServerEndToEnd(t *testing.T) {
	ours, theirs := net.Pipe()
	inner := &recordingBroker{}
	srv := NewServer(inner)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(theirs, theirs) }()

	c := NewClient(ours)
	results := make(chan error, 4)
	c.OnResult = func(err error) { results <- err }

	var psk, peer [KeyLen]byte
	psk[0], peer[31] = 9, 8
	if err := c.SetPSK(PeerConfig{Interface: "wg9", PeerID: peer}, &psk); err != nil {
		t.Fatal(err)
	}
	if err := <-results; err != nil {
		t.Fatalf("first result: %v", err)
	}
	inner.mu.Lock()
	if len(inner.cfgs) != 1 || inner.cfgs[0].Interface != "wg9" || inner.cfgs[0].PeerID != peer || inner.psks[0] != psk {
		t.Fatalf("inner broker got %+v %x", inner.cfgs, inner.psks)
	}
	inner.err = ErrNoSuchInterface
	inner.mu.Unlock()

	if err := c.SetPSK(PeerConfig{Interface: "nope"}, &psk); err != nil {
		t.Fatal(err)
	}
	if err := <-results; !errors.Is(err, ErrNoSuchInterface) {
		t.Fatalf("second result: %v", err)
	}

	c.Close()
	if err := <-done; err != nil && !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("Serve returned %v", err)
	}
}

func TestServerMalformedRequestKeepsLockstep(t *testing.T) {
	var in, out bytes.Buffer
	framing.Write(&in, []byte{1, 2, 3}) // garbage
	var psk [KeyLen]byte
	good, _ := EncodeSetPskRequest(PeerConfig{Interface: "wg0"}, &psk)
	framing.Write(&in, good)

	inner := &recordingBroker{}
	if err := NewServer(inner).Serve(&in, &out); err != nil {
		t.Fatal(err)
	}
	r1, _ := framing.Read(&out, 100)
	r2, _ := framing.Read(&out, 100)
	if !bytes.Equal(r1, []byte{1, 0, 0, 0, ReturnInternalError}) || !bytes.Equal(r2, []byte{1, 0, 0, 0, ReturnSuccess}) {
		t.Fatalf("responses %x %x", r1, r2)
	}
	if len(inner.cfgs) != 1 {
		t.Fatal("garbage must not reach the inner broker")
	}
}

func TestSwappable(t *testing.T) {
	a, b := &recordingBroker{}, &recordingBroker{}
	s := NewSwappable(a)
	var psk [KeyLen]byte
	s.SetPSK(PeerConfig{Interface: "x"}, &psk)
	s.Replace(b)
	s.SetPSK(PeerConfig{Interface: "y"}, &psk)
	if len(a.cfgs) != 1 || len(b.cfgs) != 1 || b.cfgs[0].Interface != "y" {
		t.Fatalf("a=%v b=%v", a.cfgs, b.cfgs)
	}
	if err := NewSwappable(nil).SetPSK(PeerConfig{}, &psk); err == nil {
		t.Fatal("expected error without broker")
	}
}

// TestUpstreamForwarding chains Client -> Upstream -> Server like
// rosenpass -> socket-handler -> privileged.
func TestUpstreamForwarding(t *testing.T) {
	// "Process" boundary between the socket handler and the privileged broker.
	reqR, reqW := io.Pipe()
	resR, resW := io.Pipe()
	inner := &recordingBroker{}
	go NewServer(inner).Serve(reqR, resW)
	up := NewUpstream(reqW, resR)

	ours, theirs := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- up.ServeClient(theirs) }()

	c := NewClient(ours)
	results := make(chan error, 1)
	c.OnResult = func(err error) { results <- err }
	var psk [KeyLen]byte
	psk[5] = 5
	if err := c.SetPSK(PeerConfig{Interface: "wgx"}, &psk); err != nil {
		t.Fatal(err)
	}
	if err := <-results; err != nil {
		t.Fatal(err)
	}
	inner.mu.Lock()
	if len(inner.psks) != 1 || inner.psks[0] != psk || inner.cfgs[0].Interface != "wgx" {
		t.Fatalf("inner broker got %+v", inner.cfgs)
	}
	inner.mu.Unlock()

	c.Close()
	if err := <-done; err != nil && !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("ServeClient: %v", err)
	}

	// A dead upstream is reported as such.
	reqW.Close()
	resW.Close()
	if _, err := up.Forward(make([]byte, SetPskRequestLen)); !errors.Is(err, ErrUpstream) {
		t.Fatalf("err = %v", err)
	}
}
