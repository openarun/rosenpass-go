// Package protocol implements the Rosenpass CryptoServer handshake
// (protocol versions V02 and V03), mirroring rosenpass/src/protocol/protocol.rs.
//
// The package is scoped to the cryptographic handshake: it parses and builds
// the four handshake messages (InitHello, RespHello, InitConf, EmptyData),
// maintains the peer/session index, and derives the output shared key (OSK).
// Poll and RetransmitHandshake (poll.go) drive rekeying, retransmission and
// key expiry. The cookie DoS-mitigation (HandleMsgUnderLoad, CookieReply
// handling) lives in cookie.go.
package protocol

import (
	"errors"
	"fmt"

	"rosenpass-go/internal/hashdomain"
	"rosenpass-go/internal/keyedhash"
	"rosenpass-go/internal/msgs"
)

// KeyLen is the length of symmetric keys and chaining values.
const KeyLen = keyedhash.KeyLen

// Timing constants (seconds), see constants.rs.
const (
	// BiscuitEpoch is how long a biscuit key stays young (and, again, retired).
	BiscuitEpoch = 300.0
	// EventGrace is the tolerance used when deciding whether an event happened.
	EventGrace = 0.0025
	// bce is the "before common era" timestamp used for never-initialised keys.
	bce = -3600.0 * 24.0 * 356.0 * 10_000.0
)

// Version selects the protocol version of a peer.
type Version int

const (
	// V02 uses IncorrectHmacBlake2b and Kyber512 (Round 3).
	V02 Version = iota
	// V03 uses keyed SHAKE256 and ML-KEM-512.
	V03
)

func (v Version) String() string {
	switch v {
	case V02:
		return "V02"
	case V03:
		return "V03"
	default:
		return fmt.Sprintf("Version(%d)", int(v))
	}
}

// KeyedHash returns the keyed hash primitive used by the version.
func (v Version) KeyedHash() keyedhash.Kind {
	if v == V03 {
		return keyedhash.KeyedShake256Kind
	}
	return keyedhash.IncorrectHmacBlake2bKind
}

// EphemeralKEM returns the ephemeral KEM identifier used by the version.
func (v Version) EphemeralKEM() hashdomain.EphemeralKEM {
	if v == V03 {
		return hashdomain.MLKEM512
	}
	return hashdomain.Kyber512Round3
}

func (v Version) valid() bool { return v == V02 || v == V03 }

// PeerID is the hash of a static public key, see Peer.PIDT.
type PeerID [KeyLen]byte

// SessionID is a 4-byte session identifier chosen by the party that owns it.
type SessionID [msgs.SessionIDLen]byte

// BiscuitID is the little-endian biscuit counter value.
type BiscuitID [msgs.BiscuitIDLen]byte

// PeerPtr indexes CryptoServer peers.
type PeerPtr int

// HandshakeRole records whether a party was the initiator or responder.
type HandshakeRole int

const (
	RoleInitiator HandshakeRole = iota
	RoleResponder
)

// handshakeStage tracks which message an initiator expects next.
type handshakeStage int

const (
	stageRespHello handshakeStage = iota
	stageRespConf
)

func (s handshakeStage) String() string {
	switch s {
	case stageRespHello:
		return "RespHello"
	case stageRespConf:
		return "RespConf"
	default:
		return "unknown"
	}
}

// Errors returned by the protocol layer.
var (
	ErrBufferSize       = errors.New("protocol: buffer size mismatch")
	ErrSealBroken       = errors.New("protocol: message seal broken")
	ErrUnknownVersion   = errors.New("protocol: unknown protocol version")
	ErrVersionMismatch  = errors.New("protocol: protocol version mismatch with peer")
	ErrNoSuchPeer       = errors.New("protocol: no such peer")
	ErrNoSuchSession    = errors.New("protocol: no such session")
	ErrUnexpectedMsg    = errors.New("protocol: unexpected message for session state")
	ErrOutdatedBiscuit  = errors.New("protocol: rejecting biscuit: outdated biscuit number")
	ErrNoValidHash      = errors.New("protocol: no valid hash function found for message")
	ErrStaleNonce       = errors.New("protocol: stale nonce")
	ErrNoSession        = errors.New("protocol: no current session for peer")
	ErrSessionIDInUse   = errors.New("protocol: session id already in use")
	ErrDuplicatePeer    = errors.New("protocol: peer with this id already registered")
	ErrInvalidKeyLength = errors.New("protocol: invalid key length")
	ErrNotUnderLoad     = errors.New("protocol: message type is not processed under load")
	ErrNoCookieTx       = errors.New("protocol: no last sent message to decrypt cookie reply")
)

// MsgType values on the wire.
const (
	msgInitHello   = msgs.MsgInitHello
	msgRespHello   = msgs.MsgRespHello
	msgInitConf    = msgs.MsgInitConf
	msgEmptyData   = msgs.MsgEmptyData
	msgCookieReply = msgs.MsgCookieReply
)
