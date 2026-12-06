// Package api implements the opt-in Rosenpass unix socket API, the
// counterpart of the `experiment_api` feature of rosenpass-rs
// (rosenpass/src/api).
//
// Transport: a stream-oriented unix socket. Each message is prefixed with its
// length as an unsigned 64 bit little-endian integer (package framing). File
// descriptors travel as SCM_RIGHTS ancillary data attached to the request.
//
// Every message starts with a 16 byte message type (a u128 in little-endian
// byte order, the first 128 bits of a hash domain hash), followed by the
// payload:
//
//	Ping request:               type | echo [256]byte
//	Ping response:              type | echo [256]byte
//	SupplyKeypair request:      type            (fds: secret key, public key)
//	AddListenSocket request:    type            (fds: UDP socket)
//	AddPskBroker request:       type            (fds: unix stream socket)
//	UpgradeTransport request:   type            (fds: buffer, notification socket)
//	every other response:       type | status u128 little-endian
//
// The message and the framing code are portable; the server and client need
// unix sockets and live in files restricted to unix. On other systems the
// server only returns ErrUnsupported.
package api

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
)

// ErrUnsupported is returned by the server on systems without unix socket
// file descriptor passing.
var ErrUnsupported = errors.New("the Rosenpass API is only supported on unix systems")

// MsgType is a message type as it appears on the wire.
type MsgType [16]byte

func mustMsgType(s string) MsgType {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != len(MsgType{}) {
		panic("api: bad message type " + s)
	}
	return MsgType(b)
}

// The message types. These are the bytes of the constants in rosenpass-rs'
// api/boilerplate/message_type.rs, hash domain hashes of
//
//	Rosenpass IPC API -> Rosenpass Protocol Server -> <message name>
var (
	PingRequest              = mustMsgType("23973eccc441704d0b02ea3145d34999")
	PingResponse             = mustMsgType("4ec7f6f02bbcba6448f1da14c7cf0260")
	SupplyKeypairRequest     = mustMsgType("ac91a5a64f4b21d0ac7f9b5574f73529")
	SupplyKeypairResponse    = mustMsgType("f2dc49bde2615f1040b73c16ec61edb9")
	AddListenSocketRequest   = mustMsgType("3f21434f87cca08c02c461e40816c7da")
	AddListenSocketResponse  = mustMsgType("45d50f0d93f0610598f294695dfd5f36")
	AddPskBrokerRequest      = mustMsgType("d798b8dcbd615cab8df1c63de4eba2d1")
	AddPskBrokerResponse     = mustMsgType("bd25e418ffb06930248b217e2faee353")
	UpgradeTransportRequest  = mustMsgType("b3d28ab6ed190f9d8b689378ff9082c2")
	UpgradeTransportResponse = mustMsgType("f36565fb7feefe5e915ca46de1672d22")
)

const (
	// MsgTypeLen is the size of the message type.
	MsgTypeLen = 16
	// PingEchoLen is the size of the Ping payload.
	PingEchoLen = 256
	// StatusLen is the size of a status payload (a u128).
	StatusLen = 16

	// MaxRequestLen is the largest request accepted. The Rust server reads
	// into a 4096 byte buffer; real requests are at most 272 bytes.
	MaxRequestLen = 4096
	// MaxResponseLen is the largest response the client accepts.
	MaxResponseLen = 4096
	// MaxRequestFDs is the number of descriptors accepted per request. Real
	// requests carry at most two; the headroom mirrors the Rust server.
	MaxRequestFDs = 5

	pingMsgLen   = MsgTypeLen + PingEchoLen
	statusMsgLen = MsgTypeLen + StatusLen
)

// Status values of SupplyKeypair responses.
const (
	SupplyKeypairOK                     uint64 = 0
	SupplyKeypairKeypairAlreadySupplied uint64 = 1
	SupplyKeypairInternalError          uint64 = 2 // not part of the API; the connection is closed instead
	SupplyKeypairInvalidRequest         uint64 = 3
	SupplyKeypairIOError                uint64 = 4 // deprecated
)

// Status values of AddListenSocket responses.
const (
	AddListenSocketOK             uint64 = 0
	AddListenSocketInvalidRequest uint64 = 1
	AddListenSocketInternalError  uint64 = 2
)

// Status values of AddPskBroker responses.
const (
	AddPskBrokerOK             uint64 = 0
	AddPskBrokerInvalidRequest uint64 = 1
	AddPskBrokerInternalError  uint64 = 2
)

// Status values of UpgradeTransport responses. This implementation does not
// support the shared-memory transport and always answers with
// UpgradeTransportInternalError, so clients stay on the socket transport.
const (
	UpgradeTransportOK             uint64 = 0
	UpgradeTransportInvalidRequest uint64 = 1
	UpgradeTransportInternalError  uint64 = 2
)

// Handler implements the API endpoints that need access to the server.
//
// Descriptors are owned by the API server and closed when the call returns;
// a handler that wants to keep one must duplicate it (net.FileConn,
// net.FilePacketConn and net.FileListener do).
//
// A returned error closes the connection without a response (Rust: an
// internal error in the handler); otherwise status is sent to the client.
type Handler interface {
	// SupplyKeypair receives the secret and the public key, in this order.
	SupplyKeypair(secretKey, publicKey *os.File) (status uint64, err error)
	// AddListenSocket receives a UDP socket to listen on.
	AddListenSocket(sock *os.File) (status uint64, err error)
	// AddPskBroker receives a unix stream socket connected to a PSK broker.
	AddPskBroker(sock *os.File) (status uint64, err error)
}

// EncodePing builds a Ping request or response of the given type.
func EncodePing(t MsgType, echo *[PingEchoLen]byte) []byte {
	b := make([]byte, pingMsgLen)
	copy(b, t[:])
	copy(b[MsgTypeLen:], echo[:])
	return b
}

// EncodeEmpty builds a message that has no payload, i.e. every request but Ping.
func EncodeEmpty(t MsgType) []byte {
	b := make([]byte, MsgTypeLen)
	copy(b, t[:])
	return b
}

// EncodeStatus builds a response with a status payload.
func EncodeStatus(t MsgType, status uint64) []byte {
	b := make([]byte, statusMsgLen)
	copy(b, t[:])
	binary.LittleEndian.PutUint64(b[MsgTypeLen:], status) // upper 64 bits stay zero
	return b
}

// TypeOf returns the message type at the start of msg.
func TypeOf(msg []byte) (MsgType, error) {
	var t MsgType
	if len(msg) < MsgTypeLen {
		return t, fmt.Errorf("message of %d bytes is too short for a message type", len(msg))
	}
	copy(t[:], msg)
	return t, nil
}

// DecodeStatus returns the status of a response of type t. Bytes after the
// status are not allowed in responses.
func DecodeStatus(t MsgType, msg []byte) (uint64, error) {
	got, err := TypeOf(msg)
	if err != nil {
		return 0, err
	}
	if got != t {
		return 0, fmt.Errorf("unexpected response type %x", got[:])
	}
	if len(msg) != statusMsgLen {
		return 0, fmt.Errorf("API response has invalid length %d", len(msg))
	}
	if hi := binary.LittleEndian.Uint64(msg[MsgTypeLen+8:]); hi != 0 {
		return 0, errors.New("API response status does not fit in 64 bits")
	}
	return binary.LittleEndian.Uint64(msg[MsgTypeLen:]), nil
}

// DecodePing returns the echo of a Ping response.
func DecodePing(msg []byte) (*[PingEchoLen]byte, error) {
	got, err := TypeOf(msg)
	if err != nil {
		return nil, err
	}
	if got != PingResponse {
		return nil, fmt.Errorf("unexpected response type %x", got[:])
	}
	if len(msg) != pingMsgLen {
		return nil, fmt.Errorf("API response has invalid length %d", len(msg))
	}
	return (*[PingEchoLen]byte)(msg[MsgTypeLen:]), nil
}

// minRequestLen returns the size of the request of type t. Longer buffers
// are accepted, the extra bytes are ignored (rosenpass-rs parses from the
// prefix).
func minRequestLen(t MsgType) (int, bool) {
	switch t {
	case PingRequest:
		return pingMsgLen, true
	case SupplyKeypairRequest, AddListenSocketRequest, AddPskBrokerRequest, UpgradeTransportRequest:
		return MsgTypeLen, true
	}
	return 0, false
}
