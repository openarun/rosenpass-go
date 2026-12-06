package protocol

// Replay of the Rust test vector rosenpass-rs/rosenpass/.test_vectors/
// crypto_server_test_vector_1.toml (protocol V03).
//
// The Rust test records every random value the protocol draws ("Const"
// entries) and every message and the final key it produces ("Output"
// entries). Replaying the Const values through testHooks makes the Go
// handshake deterministic, so every message must match the Rust bytes
// exactly and the final OSK must equal exchanged_key.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"rosenpass-go/internal/msgs"
)

const (
	vectorDir  = "../../testdata/crypto_server_test_vector_1"
	vectorName = "crypto_server_test_vector_1.toml"

	// exchanged_key of the vector (base64), as in the task description.
	vectorExchangedKey = "QB5ic9RyIc6RITpX74fU4WHtqkGo9lAGKf6T+X1As2A="

	// Setup entries preceding the protocol randomness: peer a/b keys (0-3),
	// psk (4), cookie secrets and biscuit keys of a (5-8) and b (9-12).
	vectorFirstProtocolEntry = 13
)

type vectorEntry struct {
	Index       int
	Type        string `toml:"entry_type"`
	Description string `toml:"description"`
	Name        string `toml:"name"`
	Value       string `toml:"value"`
	Offload     bool   `toml:"offload"`

	data []byte // decoded value
}

type testVector struct {
	entries []*vectorEntry
}

// loadVector parses the TOML file and decodes all values, including the
// offloaded ones (stored as <toml>_offloaded_value_<index>.json, a JSON string
// holding the same base64 encoding as inline values).
func loadVector(t testing.TB) *testVector {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(vectorDir, vectorName))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Entries []*vectorEntry `toml:"entries"`
	}
	if err := toml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", vectorName, err)
	}
	for i, e := range doc.Entries {
		e.Index = i
		b64 := e.Value
		if e.Offload {
			p := filepath.Join(vectorDir, fmt.Sprintf("%s_offloaded_value_%d.json", vectorName, i))
			blob, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(blob, &b64); err != nil {
				t.Fatalf("%s: %v", p, err)
			}
		}
		if b64 == "" {
			continue
		}
		if e.data, err = base64.StdEncoding.DecodeString(b64); err != nil {
			t.Fatalf("entry %d (%q): %v", i, e.Name, err)
		}
	}
	return &testVector{entries: doc.Entries}
}

// byName returns the data of the first entry with the given name.
func (v *testVector) byName(t testing.TB, name string) []byte {
	t.Helper()
	for _, e := range v.entries {
		if e.Name == name {
			return e.data
		}
	}
	t.Fatalf("vector has no entry %q", name)
	return nil
}

// named returns all entries with the given name, in order.
func (v *testVector) named(name string) []*vectorEntry {
	var out []*vectorEntry
	for _, e := range v.entries {
		if e.Name == name {
			out = append(out, e)
		}
	}
	return out
}

// messages returns the four exchanged wire messages in protocol order.
func (v *testVector) messages(t testing.TB) [4][]byte {
	t.Helper()
	var out [4][]byte
	es := v.named("message")
	if len(es) != len(out) {
		t.Fatalf("vector has %d messages, want %d", len(es), len(out))
	}
	for i, e := range es {
		out[i] = e.data
	}
	return out
}

type vectorKeys struct {
	skA, pkA, skB, pkB []byte
	psk                [KeyLen]byte
}

func (v *testVector) keys(t testing.TB) vectorKeys {
	t.Helper()
	k := vectorKeys{
		skA: v.byName(t, "peer_a_sk"),
		pkA: v.byName(t, "peer_a_pk"),
		skB: v.byName(t, "peer_b_sk"),
		pkB: v.byName(t, "peer_b_pk"),
	}
	for _, c := range []struct {
		name string
		got  []byte
		want int
	}{
		{"peer_a_sk", k.skA, staticKEM.skLen},
		{"peer_a_pk", k.pkA, staticKEM.pkLen},
		{"peer_b_sk", k.skB, staticKEM.skLen},
		{"peer_b_pk", k.pkB, staticKEM.pkLen},
	} {
		if len(c.got) != c.want {
			t.Fatalf("%s is %d bytes, want %d", c.name, len(c.got), c.want)
		}
	}
	psk := v.byName(t, "psk")
	if len(psk) != KeyLen {
		t.Fatalf("psk is %d bytes", len(psk))
	}
	copy(k.psk[:], psk)
	return k
}

// newVectorServer builds a server from the vector's static key pair, with the
// other party registered as the sole peer (V03, default OSK separator).
func newVectorServer(t testing.TB, sk, pk, peerPK []byte, psk [KeyLen]byte) *CryptoServer {
	t.Helper()
	srv, err := NewCryptoServer(sk, pk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.AddPeer(&psk, peerPK, V03, OskDomainSeparator{}, nil); err != nil {
		t.Fatal(err)
	}
	return srv
}

// replayer feeds the vector's Const entries (in recorded order) to testHooks.
type replayer struct {
	t     testing.TB
	queue []*vectorEntry
}

func (r *replayer) pop(what string, dst []byte) {
	r.t.Helper()
	if len(r.queue) == 0 {
		r.t.Fatalf("replay: vector exhausted at %s", what)
	}
	e := r.queue[0]
	r.queue = r.queue[1:]
	if len(e.data) != len(dst) {
		r.t.Fatalf("replay: %s: entry %d (%q) is %d bytes, protocol wants %d",
			what, e.Index, e.Name, len(e.data), len(dst))
	}
	copy(dst, e.data)
}

func (r *replayer) hooks() *testHooks {
	return &testHooks{
		cookieValue:   func(v []byte) { r.pop("cookie value", v) },
		sidi:          func(id *SessionID) { r.pop("sidi", id[:]) },
		sidr:          func(id *SessionID) { r.pop("sidr", id[:]) },
		ephemeralKeys: func(pk, sk []byte) { r.pop("eski", sk); r.pop("epki", pk) },
		// Rust records the shared key before the ciphertext.
		encaps:       func(ct, shk []byte) { r.pop("encaps shk", shk); r.pop("encaps ct", ct) },
		biscuitNonce: func(n []byte) { r.pop("biscuit nonce", n) },
		biscuitKey:   func(k []byte) { r.pop("cycled biscuit key", k) },
	}
}

// protocolConsts returns the Const entries consumed by the protocol hooks.
func (v *testVector) protocolConsts() []*vectorEntry {
	var out []*vectorEntry
	for _, e := range v.entries[vectorFirstProtocolEntry:] {
		if e.Type == "Const" {
			out = append(out, e)
		}
	}
	return out
}

func firstDiff(a, b []byte) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	if len(a) != len(b) {
		return n
	}
	return -1
}

func requireMsg(t *testing.T, name string, got, want []byte) {
	t.Helper()
	if bytes.Equal(got, want) {
		return
	}
	t.Fatalf("%s differs from Rust vector: len got=%d want=%d, first diff at byte %d", name, len(got), len(want), firstDiff(got, want))
}

// TestVectorCryptoServer1Replay derandomizes a Go handshake with the Const
// values of the Rust vector and requires byte-identical messages and OSK.
func TestVectorCryptoServer1Replay(t *testing.T) {
	v := loadVector(t)
	k := v.keys(t)
	want := v.messages(t)

	a := newVectorServer(t, k.skA, k.pkA, k.pkB, k.psk)
	b := newVectorServer(t, k.skB, k.pkB, k.pkA, k.psk)

	// Biscuit keys of the "de_randomize" setup step (entries 7/8 for a, 11/12
	// for b). Both start void, so the one b uses is replaced by the cycled key
	// during the replay.
	for i, srv := range []*CryptoServer{a, b} {
		base := 5 + 4*i
		copy(srv.biscuitKeys[0].value[:], v.entries[base+2].data)
		copy(srv.biscuitKeys[1].value[:], v.entries[base+3].data)
		for j, e := range v.entries[base : base+4] {
			if e.Type != "Const" || len(e.data) == 0 {
				t.Fatalf("setup entry %d malformed (j=%d)", e.Index, j)
			}
		}
	}

	r := &replayer{t: t, queue: v.protocolConsts()}
	a.hooks, b.hooks = r.hooks(), r.hooks()

	bufA := make([]byte, msgs.MaxMessageLen)
	bufB := make([]byte, msgs.MaxMessageLen)

	// msg 1: a -> b (InitHello)
	n, err := a.InitiateHandshake(0, bufA)
	if err != nil {
		t.Fatalf("InitiateHandshake: %v", err)
	}
	requireMsg(t, "message 1 (InitHello)", bufA[:n], want[0])

	// msg 2: b -> a (RespHello)
	res, err := b.HandleMsg(bufA[:n], bufB)
	if err != nil {
		t.Fatalf("b.HandleMsg(InitHello): %v", err)
	}
	requireMsg(t, "message 2 (RespHello)", bufB[:res.RespLen], want[1])

	// msg 3: a -> b (InitConf)
	res, err = a.HandleMsg(bufB[:res.RespLen], bufA)
	if err != nil {
		t.Fatalf("a.HandleMsg(RespHello): %v", err)
	}
	requireMsg(t, "message 3 (InitConf)", bufA[:res.RespLen], want[2])

	// msg 4: b -> a (EmptyData)
	res, err = b.HandleMsg(bufA[:res.RespLen], bufB)
	if err != nil {
		t.Fatalf("b.HandleMsg(InitConf): %v", err)
	}
	got4 := bufB[:res.RespLen]
	cookieOff := len(got4) - msgs.CookieSize
	requireMsg(t, "message 4 (EmptyData) up to the cookie field", got4[:cookieOff], want[3][:cookieOff])
	// The responder has no handshake, hence no cookie value, so Go leaves the
	// cookie field zero. The Rust test does not clear its transmit buffer
	// between messages: the cookie field of the recorded message 4 is stale
	// data from message 2 (the buffer's previous content), not a real cookie.
	if !bytes.Equal(got4[cookieOff:], make([]byte, msgs.CookieSize)) {
		t.Errorf("message 4 cookie field not zero: %x", got4[cookieOff:])
	}
	if !bytes.Equal(want[3][cookieOff:], want[1][cookieOff:len(want[3])]) {
		t.Errorf("vector message 4 cookie field is not the stale message 2 residue anymore; "+
			"the vector changed, re-check the comparison: %x", want[3][cookieOff:])
	}

	// a accepts the confirmation and the handshake is done.
	res, err = a.HandleMsg(bufB[:res.RespLen], bufA)
	if err != nil {
		t.Fatalf("a.HandleMsg(EmptyData): %v", err)
	}
	if res.RespLen != 0 {
		t.Fatalf("EmptyData produced a %d byte response", res.RespLen)
	}

	if len(r.queue) != 0 {
		t.Fatalf("replay: %d vector Const entries were never consumed (next: entry %d %q)",
			len(r.queue), r.queue[0].Index, r.queue[0].Name)
	}

	oskA, err := a.OSK(0)
	if err != nil {
		t.Fatal(err)
	}
	oskB, err := b.OSK(0)
	if err != nil {
		t.Fatal(err)
	}
	if oskA != oskB {
		t.Fatalf("OSK mismatch between Go parties: %x vs %x", oskA, oskB)
	}
	wantKey := v.byName(t, "exchanged_key")
	if base64.StdEncoding.EncodeToString(wantKey) != vectorExchangedKey {
		t.Fatalf("vector exchanged_key is not %s", vectorExchangedKey)
	}
	if !bytes.Equal(oskA[:], wantKey) {
		t.Fatalf("OSK = %s, Rust exchanged_key = %s", base64.StdEncoding.EncodeToString(oskA[:]), vectorExchangedKey)
	}
}

// TestVectorCryptoServer1Structure checks the recorded wire messages: type
// byte, length, and that the envelope fields are laid out as Go expects.
func TestVectorCryptoServer1Structure(t *testing.T) {
	v := loadVector(t)
	want := []struct {
		typ byte
		len int
	}{
		{msgs.MsgInitHello, 1092},
		{msgs.MsgRespHello, 1132},
		{msgs.MsgInitConf, 176},
		{msgs.MsgEmptyData, 64},
	}
	m := v.messages(t)
	for i, w := range want {
		if m[i][0] != w.typ {
			t.Errorf("message %d: type 0x%02x, want 0x%02x", i+1, m[i][0], w.typ)
		}
		if len(m[i]) != w.len {
			t.Errorf("message %d: length %d, want %d", i+1, len(m[i]), w.len)
		}
		if !bytes.Equal(m[i][1:4], []byte{0, 0, 0}) {
			t.Errorf("message %d: reserved bytes not zero: %x", i+1, m[i][1:4])
		}
	}
	if len(m[0]) != msgs.InitHelloLen || len(m[1]) != msgs.RespHelloLen ||
		len(m[2]) != msgs.InitConfLen || len(m[3]) != msgs.EmptyDataLen {
		t.Error("msgs package length constants disagree with the vector")
	}

	// Session IDs must line up across the messages.
	ih := msgs.InitHello{Payload: msgs.Envelope{Buf: m[0]}.Payload()}
	rh := msgs.RespHello{Payload: msgs.Envelope{Buf: m[1]}.Payload()}
	ic := msgs.InitConf{Payload: msgs.Envelope{Buf: m[2]}.Payload()}
	if !bytes.Equal(ih.SIDI(), rh.SIDI()) || !bytes.Equal(rh.SIDI(), ic.SIDI()) {
		t.Error("sidi differs across messages")
	}
	if !bytes.Equal(rh.SIDR(), ic.SIDR()) {
		t.Error("sidr differs between RespHello and InitConf")
	}
	if !bytes.Equal(rh.BiscuitCT(), ic.BiscuitCT()) {
		t.Error("InitConf does not echo the RespHello biscuit")
	}
}

// TestVectorStaticKeysLiveHandshake runs a non-derandomized Go handshake with
// the vector's static keys and PSK and checks both sides derive the same OSK
// (which must differ from the vector's, as the randomness differs).
func TestVectorStaticKeysLiveHandshake(t *testing.T) {
	v := loadVector(t)
	k := v.keys(t)
	a := newVectorServer(t, k.skA, k.pkA, k.pkB, k.psk)
	b := newVectorServer(t, k.skB, k.pkB, k.pkA, k.psk)

	bufA := make([]byte, msgs.MaxMessageLen)
	bufB := make([]byte, msgs.MaxMessageLen)
	n, err := a.InitiateHandshake(0, bufA)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		to      *CryptoServer
		bufIn   []byte
		bufOut  []byte
		wantTyp byte
	}{
		{b, bufA, bufB, msgs.MsgRespHello},
		{a, bufB, bufA, msgs.MsgInitConf},
		{b, bufA, bufB, msgs.MsgEmptyData},
	} {
		res, err := step.to.HandleMsg(step.bufIn[:n], step.bufOut)
		if err != nil {
			t.Fatalf("handling message: %v", err)
		}
		n = res.RespLen
		if step.bufOut[0] != step.wantTyp {
			t.Fatalf("got message type 0x%02x, want 0x%02x", step.bufOut[0], step.wantTyp)
		}
	}
	if _, err := a.HandleMsg(bufB[:n], bufA); err != nil {
		t.Fatal(err)
	}
	oskA, err := a.OSK(0)
	if err != nil {
		t.Fatal(err)
	}
	oskB, err := b.OSK(0)
	if err != nil {
		t.Fatal(err)
	}
	if oskA != oskB {
		t.Fatal("OSK mismatch in live handshake with vector keys")
	}
	if bytes.Equal(oskA[:], v.byName(t, "exchanged_key")) {
		t.Fatal("live handshake reproduced the vector key; randomness is not fresh")
	}
}
