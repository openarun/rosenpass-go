package broker

import (
	"errors"
	"fmt"
	"io"
	"sync"

	"rosenpass-go/internal/framing"
)

// ErrUpstream marks failures of the connection to the privileged broker
// process, as opposed to failures of one client connection. They are fatal
// for rosenpass-wireguard-broker-socket-handler.
var ErrUpstream = errors.New("underlying broker process failed")

// Upstream is the connection to the privileged broker process: framed
// requests go into its standard input, framed responses come from its
// standard output. Requests of all clients are serialized.
type Upstream struct {
	mu sync.Mutex
	w  io.Writer
	r  io.Reader
}

// NewUpstream returns an Upstream writing requests to w and reading
// responses from r.
func NewUpstream(w io.Writer, r io.Reader) *Upstream { return &Upstream{w: w, r: r} }

// Forward sends one request message and returns the response message.
func (u *Upstream) Forward(req []byte) ([]byte, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if err := framing.Write(u.w, req); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	res, err := framing.Read(u.r, SetPskResponseLen)
	if err != nil {
		return nil, fmt.Errorf("%w: reading response: %v", ErrUpstream, err)
	}
	return res, nil
}

// ServeClient relays the requests of one client connection until the client
// hangs up (returns nil). Requests longer than a SetPsk request are refused
// by closing the connection.
func (u *Upstream) ServeClient(c io.ReadWriter) error {
	for {
		req, err := framing.Read(c, SetPskRequestLen)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		res, err := u.Forward(req)
		clear(req)
		if err != nil {
			return err
		}
		if err := framing.Write(c, res); err != nil {
			return err
		}
	}
}
