package protocol

// testHooks lets tests override the values the protocol would otherwise draw
// from the system RNG, mirroring the Rust test-vector facility
// (assert_tv::TestVector::expose_mut_value). Each hook is called right after
// the real value has been generated and may overwrite it in place.
//
// CryptoServer.hooks is always nil in production; every method below is a
// no-op on a nil receiver or an unset hook.
type testHooks struct {
	// cookieValue overrides the initiator's per-handshake cookie value.
	cookieValue func(v []byte)
	// sidi and sidr override the initiator and responder session IDs.
	sidi, sidr func(id *SessionID)
	// ephemeralKeys overrides the ephemeral KEM key pair (IHI3).
	ephemeralKeys func(pk, sk []byte)
	// encaps overrides the ciphertext and shared key produced by every
	// encapsulation, in protocol order.
	encaps func(ct, shk []byte)
	// biscuitNonce overrides the raw XAEAD nonce before the biscuit key bit is
	// folded into its first byte.
	biscuitNonce func(n []byte)
	// biscuitKey overrides a biscuit key right after it was cycled.
	biscuitKey func(k []byte)
}

func (h *testHooks) overrideCookieValue(v []byte) {
	if h != nil && h.cookieValue != nil {
		h.cookieValue(v)
	}
}

func (h *testHooks) overrideSIDI(id *SessionID) {
	if h != nil && h.sidi != nil {
		h.sidi(id)
	}
}

func (h *testHooks) overrideSIDR(id *SessionID) {
	if h != nil && h.sidr != nil {
		h.sidr(id)
	}
}

func (h *testHooks) overrideEphemeralKeys(pk, sk []byte) {
	if h != nil && h.ephemeralKeys != nil {
		h.ephemeralKeys(pk, sk)
	}
}

func (h *testHooks) overrideEncaps(ct, shk []byte) {
	if h != nil && h.encaps != nil {
		h.encaps(ct, shk)
	}
}

func (h *testHooks) overrideBiscuitNonce(n []byte) {
	if h != nil && h.biscuitNonce != nil {
		h.biscuitNonce(n)
	}
}

func (h *testHooks) overrideBiscuitKey(k []byte) {
	if h != nil && h.biscuitKey != nil {
		h.biscuitKey(k)
	}
}
