//go:build unix

package api

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"sync"
	"syscall"

	"rosenpass-go/internal/framing"
)

// Server serves the Rosenpass API on unix sockets. Each connection is served
// by its own goroutine, one request at a time, in order.
type Server struct {
	h Handler

	mu        sync.Mutex
	closed    bool
	listeners []*net.UnixListener
	conns     map[*net.UnixConn]struct{}
	wg        sync.WaitGroup
}

// NewServer returns a server that dispatches requests to h.
func NewServer(h Handler) *Server {
	return &Server{h: h, conns: map[*net.UnixConn]struct{}{}}
}

// ListenPath binds a unix socket at path and forces mode 0600. It fails if
// the path exists. Callers should keep the parent directory 0700 so the
// socket is not renameable by other users.
func ListenPath(path string) (*net.UnixListener, error) {
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		l.Close()
		os.Remove(path)
		return nil, fmt.Errorf("chmod %q: %w", path, err)
	}
	return l, nil
}

// ListenerFromFD claims the listening unix socket fd: it duplicates it
// (close-on-exec) and closes the original descriptor.
func ListenerFromFD(fd int) (*net.UnixListener, error) {
	f := os.NewFile(uintptr(fd), "api-listen-fd")
	if f == nil {
		return nil, fmt.Errorf("invalid file descriptor %d", fd)
	}
	defer f.Close()
	l, err := net.FileListener(f)
	if err != nil {
		return nil, fmt.Errorf("file descriptor %d is not a listening socket: %w", fd, err)
	}
	ul, ok := l.(*net.UnixListener)
	if !ok {
		l.Close()
		return nil, fmt.Errorf("file descriptor %d is not a unix socket", fd)
	}
	return ul, nil
}

// ConnFromFD claims the connected unix stream socket fd: it duplicates it
// (close-on-exec) and closes the original descriptor.
func ConnFromFD(fd int) (*net.UnixConn, error) {
	f := os.NewFile(uintptr(fd), "api-stream-fd")
	if f == nil {
		return nil, fmt.Errorf("invalid file descriptor %d", fd)
	}
	defer f.Close()
	c, err := net.FileConn(f)
	if err != nil {
		return nil, fmt.Errorf("file descriptor %d is not a connected socket: %w", fd, err)
	}
	uc, ok := c.(*net.UnixConn)
	if !ok {
		c.Close()
		return nil, fmt.Errorf("file descriptor %d is not a unix socket", fd)
	}
	return uc, nil
}

// AddListener accepts API connections on l until the server is closed. The
// server owns l afterwards.
func (s *Server) AddListener(l *net.UnixListener) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		l.Close()
		return net.ErrClosed
	}
	s.listeners = append(s.listeners, l)
	s.wg.Add(1)
	s.mu.Unlock()

	go func() {
		defer s.wg.Done()
		for {
			c, err := l.AcceptUnix()
			if err != nil {
				if !errors.Is(err, net.ErrClosed) {
					slog.Warn("accepting API connection failed", "err", err)
				}
				return
			}
			if err := s.AddConn(c); err != nil {
				return
			}
		}
	}()
	return nil
}

// AddConn serves one API connection, until the peer hangs up or the server is
// closed. The server owns c afterwards.
func (s *Server) AddConn(c *net.UnixConn) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		c.Close()
		return net.ErrClosed
	}
	s.conns[c] = struct{}{}
	s.wg.Add(1)
	s.mu.Unlock()

	go func() {
		defer s.wg.Done()
		s.serveConn(c)
		s.mu.Lock()
		delete(s.conns, c)
		s.mu.Unlock()
		c.Close()
	}()
	return nil
}

// Close stops accepting, closes all connections and waits for the handlers.
func (s *Server) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	for _, l := range s.listeners {
		l.Close()
	}
	for c := range s.conns {
		c.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
	return nil
}

// fdReader reads from a unix connection and collects the descriptors that
// arrive as SCM_RIGHTS with the data.
type fdReader struct {
	c   *net.UnixConn
	oob []byte
	fds []*os.File
	err error // sticky: descriptor overflow
}

func newFDReader(c *net.UnixConn) *fdReader {
	return &fdReader{c: c, oob: make([]byte, syscall.CmsgSpace(4*MaxRequestFDs))}
}

func (r *fdReader) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	n, oobn, flags, _, err := r.c.ReadMsgUnix(p, r.oob)
	if oobn > 0 {
		r.collect(r.oob[:oobn])
	}
	if flags&syscall.MSG_CTRUNC != 0 || len(r.fds) > MaxRequestFDs {
		r.err = errors.New("too many file descriptors attached to a request")
		return 0, r.err
	}
	return n, err
}

func (r *fdReader) collect(oob []byte) {
	msgs, err := syscall.ParseSocketControlMessage(oob)
	if err != nil {
		r.err = fmt.Errorf("malformed ancillary data: %w", err)
		return
	}
	for _, m := range msgs {
		fds, err := syscall.ParseUnixRights(&m)
		if err != nil {
			continue // not SCM_RIGHTS
		}
		for _, fd := range fds {
			r.fds = append(r.fds, os.NewFile(uintptr(fd), "api-received-fd"))
		}
	}
}

// take returns and forgets the collected descriptors.
func (r *fdReader) take() []*os.File {
	fds := r.fds
	r.fds = nil
	return fds
}

func closeAll(fds []*os.File) {
	for _, f := range fds {
		f.Close()
	}
}

func (s *Server) serveConn(c *net.UnixConn) {
	r := newFDReader(c)
	defer func() { closeAll(r.take()) }()
	for {
		req, err := framing.Read(r, MaxRequestLen)
		if err != nil {
			switch {
			case errors.Is(err, io.EOF), errors.Is(err, net.ErrClosed):
				slog.Debug("API client disconnected")
			case errors.Is(err, framing.ErrTooLarge):
				slog.Warn("Received message on API that was too big to fit in our buffers; looks like the client is broken. Stopping to process messages of the client.", "err", err)
			default:
				slog.Warn("IO error while trying to read message from API socket. The connection is broken. Stopping to process messages of the client.", "err", err)
			}
			return
		}
		fds := r.take()
		res, err := s.handle(req, fds)
		closeAll(fds)
		if err != nil {
			slog.Warn("Closing API connection after error", "err", err)
			return
		}
		if err := framing.Write(c, res); err != nil {
			slog.Warn("could not write API response", "err", err)
			return
		}
	}
}

// handle processes one request. An error closes the connection.
func (s *Server) handle(req []byte, fds []*os.File) ([]byte, error) {
	t, err := TypeOf(req)
	if err != nil {
		return nil, err
	}
	need, ok := minRequestLen(t)
	if !ok {
		return nil, fmt.Errorf("invalid API message type %x", t[:])
	}
	if len(req) < need {
		return nil, fmt.Errorf("API request of type %x has %d bytes, expected %d", t[:], len(req), need)
	}

	switch t {
	case PingRequest:
		echo := (*[PingEchoLen]byte)(req[MsgTypeLen:pingMsgLen])
		return EncodePing(PingResponse, echo), nil

	case SupplyKeypairRequest:
		if len(fds) < 2 {
			slog.Debug("SupplyKeypair: secret key or public key file descriptor missing")
			return EncodeStatus(SupplyKeypairResponse, SupplyKeypairInvalidRequest), nil
		}
		status, err := s.h.SupplyKeypair(fds[0], fds[1])
		if err != nil {
			return nil, err
		}
		return EncodeStatus(SupplyKeypairResponse, status), nil

	case AddListenSocketRequest:
		if len(fds) < 1 {
			slog.Debug("AddListenSocket: socket missing")
			return EncodeStatus(AddListenSocketResponse, AddListenSocketInvalidRequest), nil
		}
		status, err := s.h.AddListenSocket(fds[0])
		if err != nil {
			return nil, err
		}
		return EncodeStatus(AddListenSocketResponse, status), nil

	case AddPskBrokerRequest:
		if len(fds) < 1 {
			slog.Debug("AddPskBroker: socket missing")
			return EncodeStatus(AddPskBrokerResponse, AddPskBrokerInvalidRequest), nil
		}
		status, err := s.h.AddPskBroker(fds[0])
		if err != nil {
			return nil, err
		}
		return EncodeStatus(AddPskBrokerResponse, status), nil

	default: // UpgradeTransportRequest
		slog.Debug("UpgradeTransport requested; the shared-memory transport is not supported")
		return EncodeStatus(UpgradeTransportResponse, UpgradeTransportInternalError), nil
	}
}
