package broker

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

// The PSK broker socket protocol of rosenpass-rs (wireguard_broker/api/msgs.rs).
// Messages are length-prefixed (package framing). Both messages start with a
// 4 byte envelope: a message type byte and three reserved bytes.
//
//	SetPsk request  (324 bytes): 0x01 | 0 0 0 | psk [32] | peer_id [32] | iface_size u8 | iface_buf [255]
//	SetPsk response   (5 bytes): 0x01 | 0 0 0 | return_code u8
//
// iface_buf holds the interface name followed by zero padding.
const (
	// MsgTypeSetPsk is the only message type.
	MsgTypeSetPsk byte = 0x01

	envelopeOverhead = 1 + 3
	// MaxIfaceLen is the longest interface name the protocol can carry.
	MaxIfaceLen = 255

	// SetPskRequestLen is the size of a request message.
	SetPskRequestLen = envelopeOverhead + KeyLen + KeyLen + 1 + MaxIfaceLen
	// SetPskResponseLen is the size of a response message.
	SetPskResponseLen = envelopeOverhead + 1
)

// Return codes of a SetPsk response.
const (
	ReturnSuccess         byte = 0x00
	ReturnInternalError   byte = 0x01
	ReturnNoSuchInterface byte = 0x02
	ReturnNoSuchPeer      byte = 0x03
)

// Errors a broker can return to be mapped onto the return codes.
var (
	ErrNoSuchInterface = errors.New("The indicated wireguard interface does not exist")
	ErrNoSuchPeer      = errors.New("The indicated peer does not exist on the wireguard interface")
	ErrInternal        = errors.New("The wireguard pre-shared-key assignment broker experienced an internal error.")
)

// ReturnCodeToError turns a return code into an error (nil for success).
func ReturnCodeToError(code byte) error {
	switch code {
	case ReturnSuccess:
		return nil
	case ReturnInternalError:
		return ErrInternal
	case ReturnNoSuchInterface:
		return ErrNoSuchInterface
	case ReturnNoSuchPeer:
		return ErrNoSuchPeer
	}
	return fmt.Errorf("invalid return code %#x", code)
}

// ErrorToReturnCode maps the error of a Broker onto a return code.
func ErrorToReturnCode(err error) byte {
	switch {
	case err == nil:
		return ReturnSuccess
	case errors.Is(err, ErrNoSuchInterface):
		return ReturnNoSuchInterface
	case errors.Is(err, ErrNoSuchPeer):
		return ReturnNoSuchPeer
	}
	return ReturnInternalError
}

// EncodeSetPskRequest builds a SetPsk request. The interface name must be at
// most MaxIfaceLen bytes; ExtraParams are not part of the protocol and are
// not transmitted (as in rosenpass-rs).
func EncodeSetPskRequest(cfg PeerConfig, psk *[KeyLen]byte) ([]byte, error) {
	if len(cfg.Interface) > MaxIfaceLen {
		return nil, errors.New("Interface name size is out of bounds.")
	}
	b := make([]byte, SetPskRequestLen)
	b[0] = MsgTypeSetPsk
	off := envelopeOverhead
	off += copy(b[off:], psk[:])
	off += copy(b[off:], cfg.PeerID[:])
	b[off] = byte(len(cfg.Interface))
	copy(b[off+1:], cfg.Interface)
	return b, nil
}

// DecodeSetPskRequest parses a SetPsk request. The message must be exactly
// SetPskRequestLen bytes long and the interface name valid UTF-8.
func DecodeSetPskRequest(b []byte) (cfg PeerConfig, psk [KeyLen]byte, err error) {
	if len(b) == 0 || b[0] != MsgTypeSetPsk {
		return cfg, psk, errors.New("invalid message")
	}
	if len(b) != SetPskRequestLen {
		return cfg, psk, fmt.Errorf("invalid message: %d bytes, expected %d", len(b), SetPskRequestLen)
	}
	off := envelopeOverhead
	off += copy(psk[:], b[off:off+KeyLen])
	off += copy(cfg.PeerID[:], b[off:off+KeyLen])
	size := int(b[off])
	iface := b[off+1 : off+1+size]
	if !utf8.Valid(iface) {
		return cfg, psk, errors.New("invalid message: interface name is not UTF-8")
	}
	cfg.Interface = string(iface)
	return cfg, psk, nil
}

// EncodeSetPskResponse builds a SetPsk response.
func EncodeSetPskResponse(code byte) []byte {
	return []byte{MsgTypeSetPsk, 0, 0, 0, code}
}

// DecodeSetPskResponse returns the return code of a SetPsk response.
func DecodeSetPskResponse(b []byte) (byte, error) {
	if len(b) != SetPskResponseLen || b[0] != MsgTypeSetPsk {
		return 0, errors.New("invalid message")
	}
	switch b[envelopeOverhead] {
	case ReturnSuccess, ReturnInternalError, ReturnNoSuchInterface, ReturnNoSuchPeer:
		return b[envelopeOverhead], nil
	}
	return 0, errors.New("invalid message")
}
