package broker

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"

	"rosenpass-go/internal/framing"
)

// writeTimeout bounds how long SetPSK waits for a stuck broker.
const writeTimeout = 10 * time.Second

// Client is a Broker that forwards keys to a PSK broker process over a
// stream socket, using the broker protocol; it is the equivalent of
// rosenpass-rs' MioBrokerClient. Use it with a unix socket connected to
// rosenpass-wireguard-broker-socket-handler.
//
// As in rosenpass-rs, SetPSK returns once the request is written. The
// broker's answer is read in the background: a failure is logged (or passed
// to OnResult).
type Client struct {
	// OnResult, if set before the first SetPSK, receives the outcome of
	// every request, in order, instead of the log. It must not block.
	OnResult func(error)

	conn net.Conn

	mu   sync.Mutex // serializes writes
	once sync.Once  // starts the reader
}

// NewClient returns a client on conn and takes ownership of it.
func NewClient(conn net.Conn) *Client { return &Client{conn: conn} }

// Close closes the connection to the broker.
func (c *Client) Close() error { return c.conn.Close() }

// SetPSK implements Broker. ExtraParams of cfg are not part of the protocol
// and are ignored.
func (c *Client) SetPSK(cfg PeerConfig, psk *[KeyLen]byte) error {
	req, err := EncodeSetPskRequest(cfg, psk)
	if err != nil {
		return err
	}
	defer clear(req)
	if len(cfg.ExtraParams) > 0 {
		slog.Debug("extra wireguard parameters are not passed to the PSK broker", "params", cfg.ExtraParams)
	}

	c.once.Do(func() { go c.readResponses() })

	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	if err := framing.Write(c.conn, req); err != nil {
		return fmt.Errorf("could not send psk to the broker: %w", err)
	}
	return nil
}

func (c *Client) readResponses() {
	for {
		msg, err := framing.Read(c.conn, 4096)
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
				slog.Warn("could not read from the PSK broker", "err", err)
			}
			return
		}
		var result error
		code, err := DecodeSetPskResponse(msg)
		if err != nil {
			slog.Warn("PSK broker sent an invalid message", "err", err)
			return // cannot resynchronize
		}
		result = ReturnCodeToError(code)
		switch {
		case c.OnResult != nil:
			c.OnResult(result)
		case result != nil:
			slog.Warn("Error from PSK broker", "err", result)
		default:
			slog.Debug("PSK broker set the psk")
		}
	}
}

// ---- swappable broker ------------------------------------------------------

// Swappable is a Broker whose target can be replaced at runtime. The
// AddPskBroker API call uses it to replace the broker of all peers.
type Swappable struct {
	mu sync.RWMutex
	b  Broker
}

// NewSwappable returns a Swappable that forwards to b.
func NewSwappable(b Broker) *Swappable { return &Swappable{b: b} }

// SetPSK implements Broker.
func (s *Swappable) SetPSK(cfg PeerConfig, psk *[KeyLen]byte) error {
	s.mu.RLock()
	b := s.b
	s.mu.RUnlock()
	if b == nil {
		return errors.New("no PSK broker configured")
	}
	return b.SetPSK(cfg, psk)
}

// Replace installs b and closes the previous broker if it is an io.Closer.
func (s *Swappable) Replace(b Broker) {
	s.mu.Lock()
	old := s.b
	s.b = b
	s.mu.Unlock()
	if c, ok := old.(io.Closer); ok {
		c.Close()
	}
}

// Close closes the current broker if it is an io.Closer.
func (s *Swappable) Close() error {
	s.mu.RLock()
	b := s.b
	s.mu.RUnlock()
	if c, ok := b.(io.Closer); ok {
		return c.Close()
	}
	return nil
}
