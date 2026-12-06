//go:build !unix

package api

import "net"

// Server is a stub: the API needs unix sockets with descriptor passing.
type Server struct{}

// NewServer returns a server on which every operation reports ErrUnsupported.
func NewServer(h Handler) *Server { return &Server{} }

// ListenPath is not supported.
func ListenPath(path string) (*net.UnixListener, error) { return nil, ErrUnsupported }

// ListenerFromFD is not supported.
func ListenerFromFD(fd int) (*net.UnixListener, error) { return nil, ErrUnsupported }

// ConnFromFD is not supported.
func ConnFromFD(fd int) (*net.UnixConn, error) { return nil, ErrUnsupported }

// AddListener is not supported.
func (s *Server) AddListener(l *net.UnixListener) error {
	l.Close()
	return ErrUnsupported
}

// AddConn is not supported.
func (s *Server) AddConn(c *net.UnixConn) error {
	c.Close()
	return ErrUnsupported
}

// Close does nothing.
func (s *Server) Close() error { return nil }
