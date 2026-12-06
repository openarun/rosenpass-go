// Package msgs defines Rosenpass wire message layouts (endian-safe byte codec).
package msgs

const (
	SessionIDLen  = 4
	BiscuitIDLen  = 12
	MACSize       = 16
	CookieSize    = 16
	MaxMessageLen = 2500

	// KEM / AEAD sizes used on the wire (Round 3 McEliece + Kyber/ML-KEM).
	StaticCTLen    = 188
	EphemeralPKLen = 800
	EphemeralCTLen = 768
	AeadTagLen     = 16
	XAeadNonceLen  = 24
	BiscuitPTLen   = 32 + 12 + 32 // pidi + biscuit_no + ck
	BiscuitCTLen   = BiscuitPTLen + XAeadNonceLen + AeadTagLen
)

// MsgType wire magic values.
const (
	MsgInitHello   byte = 0x81
	MsgRespHello   byte = 0x82
	MsgInitConf    byte = 0x83
	MsgEmptyData   byte = 0x84
	MsgCookieReply byte = 0x86
)

// Envelope overhead: type(1)+reserved(3)+mac(16)+cookie(16)
const EnvelopeOverhead = 1 + 3 + MACSize + CookieSize

const (
	InitHelloPayloadLen = SessionIDLen + EphemeralPKLen + StaticCTLen + (AeadTagLen + 32) + AeadTagLen
	InitHelloLen        = EnvelopeOverhead + InitHelloPayloadLen // 1092

	RespHelloPayloadLen = SessionIDLen + SessionIDLen + EphemeralCTLen + StaticCTLen + AeadTagLen + BiscuitCTLen
	RespHelloLen        = EnvelopeOverhead + RespHelloPayloadLen // 1132

	InitConfPayloadLen = SessionIDLen + SessionIDLen + BiscuitCTLen + AeadTagLen
	InitConfLen        = EnvelopeOverhead + InitConfPayloadLen // 176

	EmptyDataPayloadLen = SessionIDLen + 8 + AeadTagLen
	EmptyDataLen        = EnvelopeOverhead + EmptyDataPayloadLen // 64
)

const (
	// CookieEncryptedLen is nonce || ciphertext || tag of the cookie value.
	CookieEncryptedLen = XAeadNonceLen + CookieSize + AeadTagLen // 56
	// CookieReplyInnerLen is the meaningful part of a CookieReply:
	// type(1) + reserved(3) + sid(4) + cookie_encrypted(56).
	CookieReplyInnerLen = 1 + 3 + SessionIDLen + CookieEncryptedLen // 64
	// CookieReplyLen pads a CookieReply to the size of an InitHello so that
	// the reply cannot be used for amplification.
	CookieReplyLen = InitHelloLen // 1092
)

// CookieReply field accessors on the full (padded) message buffer. Unlike
// the other messages, a CookieReply has no MAC/cookie envelope.
type CookieReply struct{ Buf []byte }

func (m CookieReply) MsgType() byte           { return m.Buf[0] }
func (m CookieReply) SetMsgType(t byte)       { m.Buf[0] = t }
func (m CookieReply) Reserved() []byte        { return m.Buf[1:4] }
func (m CookieReply) SID() []byte             { return m.Buf[4:8] }
func (m CookieReply) CookieEncrypted() []byte { return m.Buf[8 : 8+CookieEncryptedLen] }
func (m CookieReply) Padding() []byte         { return m.Buf[CookieReplyInnerLen:CookieReplyLen] }

// Envelope views into a serialized buffer.
type Envelope struct {
	Buf []byte
}

func (e Envelope) MsgType() byte     { return e.Buf[0] }
func (e Envelope) SetMsgType(t byte) { e.Buf[0] = t }
func (e Envelope) Reserved() []byte  { return e.Buf[1:4] }
func (e Envelope) Payload() []byte   { return e.Buf[4 : len(e.Buf)-MACSize-CookieSize] }
func (e Envelope) MAC() []byte       { return e.Buf[len(e.Buf)-MACSize-CookieSize : len(e.Buf)-CookieSize] }
func (e Envelope) Cookie() []byte    { return e.Buf[len(e.Buf)-CookieSize:] }
func (e Envelope) BytesBeforeMAC() []byte {
	return e.Buf[:len(e.Buf)-MACSize-CookieSize]
}

// InitHello field accessors on payload.
type InitHello struct{ Payload []byte }

func (m InitHello) SIDI() []byte { return m.Payload[0:4] }
func (m InitHello) EPKI() []byte { return m.Payload[4 : 4+EphemeralPKLen] }
func (m InitHello) SCTR() []byte { return m.Payload[4+EphemeralPKLen : 4+EphemeralPKLen+StaticCTLen] }
func (m InitHello) PIDICT() []byte {
	off := 4 + EphemeralPKLen + StaticCTLen
	return m.Payload[off : off+AeadTagLen+32]
}
func (m InitHello) Auth() []byte {
	off := 4 + EphemeralPKLen + StaticCTLen + AeadTagLen + 32
	return m.Payload[off : off+AeadTagLen]
}

// RespHello field accessors.
type RespHello struct{ Payload []byte }

func (m RespHello) SIDR() []byte { return m.Payload[0:4] }
func (m RespHello) SIDI() []byte { return m.Payload[4:8] }
func (m RespHello) ECTI() []byte { return m.Payload[8 : 8+EphemeralCTLen] }
func (m RespHello) SCTI() []byte {
	return m.Payload[8+EphemeralCTLen : 8+EphemeralCTLen+StaticCTLen]
}
func (m RespHello) Auth() []byte {
	off := 8 + EphemeralCTLen + StaticCTLen
	return m.Payload[off : off+AeadTagLen]
}
func (m RespHello) BiscuitCT() []byte {
	off := 8 + EphemeralCTLen + StaticCTLen + AeadTagLen
	return m.Payload[off : off+BiscuitCTLen]
}

// InitConf field accessors.
type InitConf struct{ Payload []byte }

func (m InitConf) SIDI() []byte { return m.Payload[0:4] }
func (m InitConf) SIDR() []byte { return m.Payload[4:8] }
func (m InitConf) BiscuitCT() []byte {
	return m.Payload[8 : 8+BiscuitCTLen]
}
func (m InitConf) Auth() []byte {
	off := 8 + BiscuitCTLen
	return m.Payload[off : off+AeadTagLen]
}

// EmptyData field accessors.
type EmptyData struct{ Payload []byte }

func (m EmptyData) SID() []byte  { return m.Payload[0:4] }
func (m EmptyData) CTR() []byte  { return m.Payload[4:12] }
func (m EmptyData) Auth() []byte { return m.Payload[12 : 12+AeadTagLen] }

// Biscuit plaintext layout.
type Biscuit struct{ PT []byte }

func (b Biscuit) PIDI() []byte      { return b.PT[0:32] }
func (b Biscuit) BiscuitNo() []byte { return b.PT[32:44] }
func (b Biscuit) CK() []byte        { return b.PT[44:76] }
