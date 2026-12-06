package broker

import (
	"errors"
	"io"
	"log/slog"

	"rosenpass-go/internal/framing"
)

// Server answers SetPsk requests of the PSK broker protocol by calling an
// inner Broker; it is the counterpart of rosenpass-rs' BrokerServer and the
// core of rosenpass-wireguard-broker-privileged.
type Server struct {
	inner Broker
}

// NewServer returns a server that applies keys with inner.
func NewServer(inner Broker) *Server { return &Server{inner: inner} }

// HandleMessage processes one request message and returns the response
// message. An error means the request was malformed; no key was set.
func (s *Server) HandleMessage(req []byte) ([]byte, error) {
	cfg, psk, err := DecodeSetPskRequest(req)
	if err != nil {
		return nil, err
	}
	err = s.inner.SetPSK(cfg, &psk)
	clear(psk[:])
	if err != nil {
		slog.Error("Error setting PSK", "err", err)
	}
	return EncodeSetPskResponse(ErrorToReturnCode(err)), nil
}

// Serve reads framed requests from r and writes framed responses to w until
// r ends (a clean end returns nil).
//
// rosenpass-rs skips the response for a malformed request, which leaves the
// client waiting forever; here the client gets an internal error instead and
// the stream stays in lockstep.
func (s *Server) Serve(r io.Reader, w io.Writer) error {
	for {
		req, err := framing.Read(r, SetPskRequestLen)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		res, err := s.HandleMessage(req)
		if err != nil {
			slog.Error("Error processing message for wireguard PSK broker", "err", err)
			res = EncodeSetPskResponse(ReturnInternalError)
		}
		if err := framing.Write(w, res); err != nil {
			return err
		}
	}
}
