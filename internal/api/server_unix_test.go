//go:build unix

package api

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"rosenpass-go/internal/framing"
)

type fakeHandler struct {
	mu          sync.Mutex
	sk, pk      []byte
	listenAddr  string
	brokerPeer  string
	supplyErr   error
	supplyState uint64
}

func (h *fakeHandler) SupplyKeypair(sk, pk *os.File) (uint64, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.supplyErr != nil {
		return 0, h.supplyErr
	}
	var err error
	if h.sk, err = io.ReadAll(sk); err != nil {
		return SupplyKeypairInvalidRequest, nil
	}
	if h.pk, err = io.ReadAll(pk); err != nil {
		return SupplyKeypairInvalidRequest, nil
	}
	return h.supplyState, nil
}

func (h *fakeHandler) get() (sk, pk []byte, listenAddr string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.sk, h.pk, h.listenAddr
}

func (h *fakeHandler) setSupplyState(s uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.supplyState = s
}

func (h *fakeHandler) AddListenSocket(f *os.File) (uint64, error) {
	pc, err := net.FilePacketConn(f)
	if err != nil {
		return AddListenSocketInvalidRequest, nil
	}
	defer pc.Close()
	h.mu.Lock()
	h.listenAddr = pc.LocalAddr().String()
	h.mu.Unlock()
	return AddListenSocketOK, nil
}

func (h *fakeHandler) AddPskBroker(f *os.File) (uint64, error) {
	c, err := net.FileConn(f)
	if err != nil {
		return AddPskBrokerInvalidRequest, nil
	}
	defer c.Close()
	// Say hello to prove the descriptor works: write one framed message.
	if err := framing.Write(c, []byte("hello from handler")); err != nil {
		return AddPskBrokerInternalError, nil
	}
	return AddPskBrokerOK, nil
}

// socketPair returns the two ends of a connected unix stream socket pair.
func socketPair(t *testing.T) (a, b *net.UnixConn) {
	t.Helper()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	conv := func(fd int) *net.UnixConn {
		f := os.NewFile(uintptr(fd), "pair")
		defer f.Close()
		c, err := net.FileConn(f)
		if err != nil {
			t.Fatal(err)
		}
		return c.(*net.UnixConn)
	}
	a, b = conv(fds[0]), conv(fds[1])
	t.Cleanup(func() { a.Close(); b.Close() })
	return a, b
}

func startServer(t *testing.T, h Handler) (*Server, *Client, *net.UnixConn) {
	t.Helper()
	srv := NewServer(h)
	ours, theirs := socketPair(t)
	if err := srv.AddConn(theirs); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	return srv, NewClient(ours), ours
}

func TestPingRoundTrip(t *testing.T) {
	_, c, _ := startServer(t, &fakeHandler{})

	var echo [PingEchoLen]byte
	for i := range echo {
		echo[i] = byte(255 - i)
	}
	got, err := c.Ping(echo)
	if err != nil {
		t.Fatal(err)
	}
	if got != echo {
		t.Fatal("ping echo differs")
	}
	// A second request on the same connection.
	echo[0] ^= 0xff
	if got, err = c.Ping(echo); err != nil || got != echo {
		t.Fatalf("second ping: %v", err)
	}
}

// TestPingWireBytes sends hand-assembled bytes and checks the raw response, so
// that the wire format does not depend on the Go client.
func TestPingWireBytes(t *testing.T) {
	_, _, conn := startServer(t, &fakeHandler{})

	echo := bytes.Repeat([]byte{0x5a}, 256)
	typeReq := []byte{0x23, 0x97, 0x3e, 0xcc, 0xc4, 0x41, 0x70, 0x4d, 0x0b, 0x02, 0xea, 0x31, 0x45, 0xd3, 0x49, 0x99}
	typeRes := []byte{0x4e, 0xc7, 0xf6, 0xf0, 0x2b, 0xbc, 0xba, 0x64, 0x48, 0xf1, 0xda, 0x14, 0xc7, 0xcf, 0x02, 0x60}

	req := append([]byte{0x10, 0x01, 0, 0, 0, 0, 0, 0}, typeReq...) // 272 = 0x110, little endian u64
	req[0], req[1] = 0x10, 0x01
	req = append(req, echo...)
	if _, err := conn.Write(req); err != nil {
		t.Fatal(err)
	}

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	res := make([]byte, 8+272)
	if _, err := io.ReadFull(conn, res); err != nil {
		t.Fatal(err)
	}
	want := append([]byte{0x10, 0x01, 0, 0, 0, 0, 0, 0}, typeRes...)
	want = append(want, echo...)
	if !bytes.Equal(res, want) {
		t.Fatalf("response bytes\n%x\nwant\n%x", res, want)
	}
}

func TestSupplyKeypairPassesFDs(t *testing.T) {
	h := &fakeHandler{}
	_, c, _ := startServer(t, h)

	dir := t.TempDir()
	write := func(name, content string) *os.File {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	sk, pk := write("sk", "secret-key-bytes"), write("pk", "public-key-bytes")

	if err := c.SupplyKeypair(sk, pk); err != nil {
		t.Fatal(err)
	}
	if gsk, gpk, _ := h.get(); string(gsk) != "secret-key-bytes" || string(gpk) != "public-key-bytes" {
		t.Fatalf("handler got sk=%q pk=%q", gsk, gpk)
	}

	// Status codes come back as errors.
	h.setSupplyState(SupplyKeypairKeypairAlreadySupplied)
	if err := c.SupplyKeypair(sk, pk); err == nil || err.Error() != "Server already has a keypair" {
		t.Fatalf("err = %v", err)
	}

	// Missing descriptors: INVALID_REQUEST, without bothering the handler.
	res, err := c.Call(EncodeEmpty(SupplyKeypairRequest), sk)
	if err != nil {
		t.Fatal(err)
	}
	if st, err := DecodeStatus(SupplyKeypairResponse, res); err != nil || st != SupplyKeypairInvalidRequest {
		t.Fatalf("status %d err %v", st, err)
	}
}

func TestSupplyKeypairInternalErrorClosesConnection(t *testing.T) {
	h := &fakeHandler{supplyErr: errors.New("boom")}
	_, c, _ := startServer(t, h)
	f, _ := os.Open(os.DevNull)
	defer f.Close()
	if _, err := c.Call(EncodeEmpty(SupplyKeypairRequest), f, f); err == nil {
		t.Fatal("expected the connection to be closed without a response")
	}
}

func TestAddListenSocketPassesUDPSocket(t *testing.T) {
	h := &fakeHandler{}
	_, c, _ := startServer(t, h)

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

	if err := c.AddListenSocket(f); err != nil {
		t.Fatal(err)
	}
	if _, _, got := h.get(); got != udp.LocalAddr().String() {
		t.Fatalf("handler saw %q, want %q", got, udp.LocalAddr())
	}

	// A regular file is not a socket.
	null, _ := os.Open(os.DevNull)
	defer null.Close()
	if err := c.AddListenSocket(null); err == nil {
		t.Fatal("non-socket accepted")
	}
}

func TestAddPskBrokerPassesStreamSocket(t *testing.T) {
	_, c, _ := startServer(t, &fakeHandler{})

	mine, theirs := socketPair(t)
	f, err := theirs.File()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if err := c.AddPskBroker(f); err != nil {
		t.Fatal(err)
	}
	mine.SetReadDeadline(time.Now().Add(5 * time.Second))
	msg, err := framing.Read(mine, 100)
	if err != nil || string(msg) != "hello from handler" {
		t.Fatalf("msg %q err %v", msg, err)
	}
}

func TestUpgradeTransportIsRefused(t *testing.T) {
	_, c, _ := startServer(t, &fakeHandler{})
	res, err := c.Call(EncodeEmpty(UpgradeTransportRequest))
	if err != nil {
		t.Fatal(err)
	}
	if st, err := DecodeStatus(UpgradeTransportResponse, res); err != nil || st == UpgradeTransportOK {
		t.Fatalf("status %d err %v", st, err)
	}
}

func TestBadRequestsCloseConnection(t *testing.T) {
	for name, req := range map[string][]byte{
		"unknown type": bytes.Repeat([]byte{0xee}, 16),
		"short":        {1, 2, 3},
		"short ping":   append(append([]byte{}, PingRequest[:]...), 1, 2, 3),
	} {
		t.Run(name, func(t *testing.T) {
			_, _, conn := startServer(t, &fakeHandler{})
			if err := framing.Write(conn, req); err != nil {
				t.Fatal(err)
			}
			conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			if _, err := framing.Read(conn, 4096); err == nil {
				t.Fatal("expected connection to be closed")
			}
		})
	}

	t.Run("oversized", func(t *testing.T) {
		_, _, conn := startServer(t, &fakeHandler{})
		conn.Write([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x7f})
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := framing.Read(conn, 4096); err == nil {
			t.Fatal("expected connection to be closed")
		}
	})
}

func TestListenPathAndFromFD(t *testing.T) {
	dir, err := os.MkdirTemp("", "rpapi")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "api.sock")

	srv := NewServer(&fakeHandler{})
	defer srv.Close()
	l, err := ListenPath(path)
	if errors.Is(err, syscall.EPERM) {
		t.Skip("binding unix sockets is not permitted here (sandbox)")
	}
	if err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if st.Mode().Perm() != 0o600 {
		t.Fatalf("ListenPath mode = %o, want 0600", st.Mode().Perm())
	}
	if err := srv.AddListener(l); err != nil {
		t.Fatal(err)
	}
	if _, err := ListenPath(path); err == nil {
		t.Fatal("binding an existing path must fail")
	}

	c, err := Dial(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var echo [PingEchoLen]byte
	echo[7] = 7
	if got, err := c.Ping(echo); err != nil || got != echo {
		t.Fatalf("ping via listener: %v", err)
	}

	// listen_fd: claim a descriptor of a listener bound by someone else.
	path2 := filepath.Join(dir, "fd.sock")
	l2, err := net.ListenUnix("unix", &net.UnixAddr{Name: path2, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	f, err := l2.File()
	if err != nil {
		t.Fatal(err)
	}
	l2.SetUnlinkOnClose(false) // the path must survive: l3 serves it now
	l3, err := ListenerFromFD(int(f.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	l2.Close()
	if err := srv.AddListener(l3); err != nil {
		t.Fatal(err)
	}
	c2, err := Dial(path2)
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	if got, err := c2.Ping(echo); err != nil || got != echo {
		t.Fatalf("ping via listen fd: %v", err)
	}

	if _, err := ListenerFromFD(-1); err == nil {
		t.Fatal("invalid fd accepted")
	}
}
