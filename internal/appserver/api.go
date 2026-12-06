package appserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"sync"
	"time"

	"rosenpass-go/internal/api"
	"rosenpass-go/internal/broker"
	"rosenpass-go/internal/keyfile"
	"rosenpass-go/internal/msgs"
	"rosenpass-go/internal/protocol"
)

// This file connects the Server to the opt-in unix socket API (package api):
// keys may be supplied late (SupplyKeypair), UDP sockets and the PSK broker
// can be handed in at runtime.
//
// The API serves each connection in its own goroutine. Anything that touches
// the state of the Server is shipped to the goroutine running Run as a
// command (post), so that Run stays the only owner of the state.

var errStopped = errors.New("the server is not running")

// dynamic is the state needed for the API; it is embedded in Server.
type dynamic struct {
	// socksMu guards appends to Server.socks against Close. Run reads
	// Server.socks without the lock: it is the only goroutine that appends
	// once it runs.
	socksMu     sync.Mutex
	socksClosed bool

	// cmds carries commands from the API goroutines to Run.
	cmds chan func()
	// stopped is closed when the server is closed.
	stopped chan struct{}

	apiSrv *api.Server

	// Set by Run, used by the goroutine running Run only.
	rx      chan packet
	runCtx  context.Context
	readers *sync.WaitGroup
}

func (d *dynamic) init() {
	d.cmds = make(chan func(), 16)
	d.stopped = make(chan struct{})
}

// post runs fn on the goroutine running Run and waits for it to finish.
func (s *Server) post(fn func()) error {
	done := make(chan struct{})
	select {
	case s.cmds <- func() { fn(); close(done) }:
	case <-s.stopped:
		return errStopped
	}
	select {
	case <-done:
		return nil
	case <-s.stopped:
		return errStopped
	}
}

// startAPI binds the configured API sources and starts serving them.
func (s *Server) startAPI() error {
	a := s.opts.API
	if !a.HasSources() {
		return nil
	}
	s.apiSrv = api.NewServer(&apiHandler{s})
	for _, path := range a.ListenPath {
		l, err := api.ListenPath(path)
		if err != nil {
			return fmt.Errorf("could not listen for API connections on %q: %w", path, err)
		}
		if err := s.apiSrv.AddListener(l); err != nil {
			return err
		}
	}
	for _, fd := range a.ListenFD {
		l, err := api.ListenerFromFD(fd)
		if err != nil {
			return fmt.Errorf("could not use API listen socket: %w", err)
		}
		if err := s.apiSrv.AddListener(l); err != nil {
			return err
		}
	}
	for _, fd := range a.StreamFD {
		c, err := api.ConnFromFD(fd)
		if err != nil {
			return fmt.Errorf("could not use API connection: %w", err)
		}
		if err := s.apiSrv.AddConn(c); err != nil {
			return err
		}
	}
	return nil
}

// closeAPI stops the API; it is part of Close.
func (s *Server) closeAPI() {
	if s.apiSrv != nil {
		s.apiSrv.Close()
	}
}

// ---- sockets ---------------------------------------------------------------

// appendSock adds c to the sockets unless the server is closed.
func (s *Server) appendSock(c *net.UDPConn) (int, error) {
	s.socksMu.Lock()
	defer s.socksMu.Unlock()
	if s.socksClosed {
		return 0, net.ErrClosed
	}
	s.socks = append(s.socks, c)
	return len(s.socks) - 1, nil
}

// startReader receives datagrams on socket i and queues them for Run.
// Only the goroutine running Run may call it, once Run began.
func (s *Server) startReader(i int, c *net.UDPConn) {
	ctx, rx := s.runCtx, s.rx
	s.readers.Add(1)
	go func() {
		defer s.readers.Done()
		buf := make([]byte, 4*msgs.MaxMessageLen)
		for {
			n, from, err := c.ReadFromUDPAddrPort(buf)
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}
				select {
				case <-ctx.Done():
					return
				default:
				}
				slog.Warn("udp receive failed", "err", err)
				time.Sleep(10 * time.Millisecond)
				continue
			}
			p := packet{data: append([]byte(nil), buf[:n]...), from: endpoint{sock: i, addr: netip.AddrPortFrom(from.Addr().Unmap(), from.Port())}}
			select {
			case rx <- p:
			case <-ctx.Done():
				return
			}
		}
	}()
}

// beginRun prepares the readers of Run and starts one for every socket.
func (s *Server) beginRun(ctx context.Context, rx chan packet, readers *sync.WaitGroup) {
	s.runCtx, s.rx, s.readers = ctx, rx, readers
	for i, c := range s.socks {
		s.startReader(i, c)
	}
}

// runCommands executes the commands that are queued, without blocking.
func (s *Server) runCommands() {
	for {
		select {
		case fn := <-s.cmds:
			fn()
		default:
			return
		}
	}
}

// idle is the main loop while there is no keypair yet: no cryptographic
// operation is possible, so incoming protocol messages are dropped and only
// API commands are served. It returns false if ctx is done.
func (s *Server) idle(ctx context.Context, rx chan packet) bool {
	select {
	case <-ctx.Done():
		return false
	case fn := <-s.cmds:
		fn()
	case <-rx:
		slog.Debug("dropping a message: no keypair has been supplied yet")
	}
	return true
}

// installKeypair creates the crypto server from a keypair supplied through
// the API and registers the peers added so far. It runs inside Run.
func (s *Server) installKeypair(sk, pk []byte) (status uint64, err error) {
	if s.crypto != nil {
		return api.SupplyKeypairKeypairAlreadySupplied, errors.New("CryptoServer already built")
	}
	crypto, err := protocol.NewCryptoServer(sk, pk)
	if err != nil {
		return api.SupplyKeypairInvalidRequest, err
	}
	for _, p := range s.peers {
		cfg := p.cfg
		var psk *[protocol.KeyLen]byte
		if cfg.PSK != nil {
			psk = (*[protocol.KeyLen]byte)(cfg.PSK)
		}
		ptr, err := crypto.AddPeer(psk, cfg.PublicKey, cfg.Version, cfg.OSK, cfg.WGBinding)
		if err != nil {
			return api.SupplyKeypairInternalError, fmt.Errorf("could not add peer to the new CryptoServer: %w", err)
		}
		if ptr != p.ptr {
			return api.SupplyKeypairInternalError, errors.New("peer index out of sync")
		}
	}
	s.crypto = crypto
	return api.SupplyKeypairOK, nil
}

// ---- the API handler -------------------------------------------------------

type apiHandler struct{ s *Server }

// readExactKey reads exactly n bytes from f, and checks that f ends there.
func readExactKey(f *os.File, n int) ([]byte, error) {
	buf := make([]byte, n)
	if _, err := io.ReadFull(f, buf); err != nil {
		clear(buf)
		return nil, err
	}
	var extra [1]byte
	if k, err := f.Read(extra[:]); k != 0 || err != io.EOF {
		clear(buf)
		return nil, errors.New("file is longer than the key")
	}
	return buf, nil
}

func (h *apiHandler) SupplyKeypair(skf, pkf *os.File) (uint64, error) {
	sk, err := readExactKey(skf, keyfile.SecretKeyLen)
	if err != nil {
		slog.Debug("SupplyKeypair: could not read the secret key", "err", err)
		return api.SupplyKeypairInvalidRequest, nil
	}
	defer clear(sk)
	pk, err := readExactKey(pkf, keyfile.PublicKeyLen)
	if err != nil {
		slog.Debug("SupplyKeypair: could not read the public key", "err", err)
		return api.SupplyKeypairInvalidRequest, nil
	}
	defer clear(pk)

	var status uint64
	var ierr error
	if err := h.s.post(func() { status, ierr = h.s.installKeypair(sk, pk) }); err != nil {
		return 0, err
	}
	switch {
	case ierr == nil:
		slog.Debug("keypair supplied through the API")
		return status, nil
	case status == api.SupplyKeypairInternalError:
		return 0, ierr // closes the connection, as rosenpass-rs
	default:
		slog.Debug("SupplyKeypair request refused", "err", ierr)
		return status, nil
	}
}

func (h *apiHandler) AddListenSocket(f *os.File) (uint64, error) {
	pc, err := net.FilePacketConn(f) // duplicates the descriptor
	if err != nil {
		slog.Debug("AddListenSocket: not a datagram socket", "err", err)
		return api.AddListenSocketInvalidRequest, nil
	}
	uc, ok := pc.(*net.UDPConn)
	if !ok {
		pc.Close()
		slog.Debug("AddListenSocket: not a UDP socket")
		return api.AddListenSocketInvalidRequest, nil
	}

	var rerr error
	if err := h.s.post(func() { rerr = h.s.registerListenSocket(uc) }); err != nil {
		uc.Close()
		slog.Warn("Internal error processing AddListenSocket API request", "err", err)
		return api.AddListenSocketInternalError, nil
	}
	if rerr != nil {
		uc.Close()
		slog.Warn("Internal error processing AddListenSocket API request", "err", rerr)
		return api.AddListenSocketInternalError, nil
	}
	return api.AddListenSocketOK, nil
}

// registerListenSocket adds a UDP socket while Run runs.
func (s *Server) registerListenSocket(c *net.UDPConn) error {
	i, err := s.appendSock(c)
	if err != nil {
		return err
	}
	s.startReader(i, c)
	return nil
}

func (h *apiHandler) AddPskBroker(f *os.File) (uint64, error) {
	if h.s.opts.Broker == nil {
		slog.Warn("AddPskBroker API request, but the server has no replaceable PSK broker")
		return api.AddPskBrokerInternalError, nil
	}
	c, err := net.FileConn(f) // duplicates the descriptor
	if err != nil {
		slog.Debug("AddPskBroker: not a socket", "err", err)
		return api.AddPskBrokerInvalidRequest, nil
	}
	if uc, ok := c.(*net.UnixConn); !ok || uc.LocalAddr().Network() != "unix" {
		c.Close()
		slog.Debug("AddPskBroker: not a unix stream socket")
		return api.AddPskBrokerInvalidRequest, nil
	}
	// As in rosenpass-rs, the new broker replaces the existing one for all
	// peers.
	h.s.opts.Broker.Replace(broker.NewClient(c))
	return api.AddPskBrokerOK, nil
}
