//go:build unix

package api

import (
	"errors"
	"fmt"
	"net"
	"os"
	"runtime"
	"syscall"

	"rosenpass-go/internal/framing"
)

// Client is a synchronous client of the Rosenpass API. It is not safe for
// concurrent use.
type Client struct {
	conn *net.UnixConn
}

// Dial connects to the API socket at path.
func Dial(path string) (*Client, error) {
	c, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	return NewClient(c), nil
}

// NewClient returns a client that talks over c and owns it.
func NewClient(c *net.UnixConn) *Client { return &Client{conn: c} }

// Close closes the connection.
func (c *Client) Close() error { return c.conn.Close() }

// Call sends one request with fds attached and returns the response message.
func (c *Client) Call(req []byte, fds ...*os.File) ([]byte, error) {
	var oob []byte
	if len(fds) > 0 {
		raw := make([]int, 0, len(fds))
		for _, f := range fds {
			sc, err := f.SyscallConn()
			if err != nil {
				return nil, err
			}
			if err := sc.Control(func(fd uintptr) { raw = append(raw, int(fd)) }); err != nil {
				return nil, err
			}
		}
		oob = syscall.UnixRights(raw...)
	}

	// One sendmsg for the header and the message, so the descriptors are
	// attached to the first byte.
	frame := framing.Encode(req)
	n, _, err := c.conn.WriteMsgUnix(frame, oob, nil)
	runtime.KeepAlive(fds)
	if err != nil {
		return nil, err
	}
	if n < len(frame) {
		if _, err := c.conn.Write(frame[n:]); err != nil {
			return nil, err
		}
	}
	return framing.Read(c.conn, MaxResponseLen)
}

// Ping returns the echoed bytes.
func (c *Client) Ping(echo [PingEchoLen]byte) ([PingEchoLen]byte, error) {
	res, err := c.Call(EncodePing(PingRequest, &echo))
	if err != nil {
		return [PingEchoLen]byte{}, err
	}
	out, err := DecodePing(res)
	if err != nil {
		return [PingEchoLen]byte{}, err
	}
	return *out, nil
}

func (c *Client) status(t MsgType, resp MsgType, fds ...*os.File) (uint64, error) {
	res, err := c.Call(EncodeEmpty(t), fds...)
	if err != nil {
		return 0, err
	}
	return DecodeStatus(resp, res)
}

// SupplyKeypair hands the server its static key pair; the files must hold
// exactly the raw secret and public key at their current offset.
func (c *Client) SupplyKeypair(secretKey, publicKey *os.File) error {
	st, err := c.status(SupplyKeypairRequest, SupplyKeypairResponse, secretKey, publicKey)
	if err != nil {
		return err
	}
	switch st {
	case SupplyKeypairOK:
		return nil
	case SupplyKeypairKeypairAlreadySupplied:
		return errors.New("Server already has a keypair")
	case SupplyKeypairInvalidRequest:
		return errors.New("Server rejected the keypair as invalid")
	case SupplyKeypairInternalError:
		return errors.New("Server failed internally while loading the keypair")
	case SupplyKeypairIOError:
		return errors.New("Server failed to read the keypair")
	}
	return fmt.Errorf("SupplyKeypair failed with unknown status %d", st)
}

// AddListenSocket hands the server a UDP socket to listen on.
func (c *Client) AddListenSocket(sock *os.File) error {
	st, err := c.status(AddListenSocketRequest, AddListenSocketResponse, sock)
	if err != nil {
		return err
	}
	switch st {
	case AddListenSocketOK:
		return nil
	case AddListenSocketInvalidRequest:
		return errors.New("Server rejected the listen socket as invalid")
	case AddListenSocketInternalError:
		return errors.New("Server failed internally while adding the listen socket")
	}
	return fmt.Errorf("AddListenSocket failed with unknown status %d", st)
}

// AddPskBroker hands the server a unix stream socket connected to a PSK broker.
func (c *Client) AddPskBroker(sock *os.File) error {
	st, err := c.status(AddPskBrokerRequest, AddPskBrokerResponse, sock)
	if err != nil {
		return err
	}
	switch st {
	case AddPskBrokerOK:
		return nil
	case AddPskBrokerInvalidRequest:
		return errors.New("Server rejected the PSK broker socket as invalid")
	case AddPskBrokerInternalError:
		return errors.New("Server failed internally while adding the PSK broker")
	}
	return fmt.Errorf("AddPskBroker failed with unknown status %d", st)
}
