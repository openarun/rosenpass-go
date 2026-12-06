package api

import (
	"bytes"
	"os"
	"regexp"
	"testing"

	"rosenpass-go/internal/hashdomain"
	"rosenpass-go/internal/keyedhash"
)

var allTypes = map[string]MsgType{
	"Ping Request":               PingRequest,
	"Ping Response":              PingResponse,
	"Supply Keypair Request":     SupplyKeypairRequest,
	"Supply Keypair Response":    SupplyKeypairResponse,
	"Add Listen Socket Request":  AddListenSocketRequest,
	"Add Listen Socket Response": AddListenSocketResponse,
	"Add Psk Broker Request":     AddPskBrokerRequest,
	"Add Psk Broker Response":    AddPskBrokerResponse,
	"Upgrade Transport Request":  UpgradeTransportRequest,
	"Upgrade Transport Response": UpgradeTransportResponse,
}

// The message types are the first 16 bytes of the hash domain hash of
// "Rosenpass IPC API" -> "Rosenpass Protocol Server" -> <name>, computed with
// the (incorrect) HMAC-BLAKE2b, see rosenpass-rs' bin/gen-ipc-msg-types.rs.
func TestMessageTypesMatchHashDomain(t *testing.T) {
	for name, want := range allTypes {
		d := hashdomain.Zero(keyedhash.IncorrectHmacBlake2bKind)
		for _, label := range []string{"Rosenpass IPC API", "Rosenpass Protocol Server", name} {
			var err error
			if d, err = d.Mix([]byte(label)); err != nil {
				t.Fatal(err)
			}
		}
		v := d.IntoValue()
		if !bytes.Equal(v[:16], want[:]) {
			t.Errorf("%s: hash domain gives %x, constant is %x", name, v[:16], want[:])
		}
	}
}

// If the Rust sources are checked out next to this module, compare against the
// constants in message_type.rs byte for byte.
func TestMessageTypesMatchRustSource(t *testing.T) {
	src, err := os.ReadFile("../../../rosenpass-rs/rosenpass/src/api/boilerplate/message_type.rs")
	if err != nil {
		t.Skip("rosenpass-rs sources not available")
	}
	re := regexp.MustCompile(`(?s)// hash domain hash of: Rosenpass IPC API -> Rosenpass Protocol Server -> ([A-Za-z ]+)\n(?:pub )?const [A-Z_]+: RawMsgType =\s*RawMsgType::from_le_bytes\(hex!\("([0-9a-f ]+)"\)\)|// Blake2b: Rosenpass IPC API -> Rosenpass Protocol Server -> ([A-Za-z ]+)\nconst [A-Z_]+: RawMsgType =\s*RawMsgType::from_le_bytes\(hex!\("([0-9a-f ]+)"\)\)`)
	found := 0
	for _, m := range re.FindAllStringSubmatch(string(src), -1) {
		name, hexs := m[1], m[2]
		if name == "" {
			name, hexs = m[3], m[4]
		}
		got, ok := allTypes[name]
		if !ok {
			t.Fatalf("unknown message %q in Rust source", name)
		}
		clean := regexp.MustCompile(` `).ReplaceAllString(hexs, "")
		if want := mustMsgType(clean); want != got {
			t.Errorf("%s: Rust %x, Go %x", name, want[:], got[:])
		}
		found++
	}
	if found != len(allTypes) {
		t.Fatalf("matched %d of %d constants in the Rust source", found, len(allTypes))
	}
}

func TestEncodeBytes(t *testing.T) {
	var echo [PingEchoLen]byte
	for i := range echo {
		echo[i] = byte(i)
	}
	ping := EncodePing(PingRequest, &echo)
	if len(ping) != 16+256 || !bytes.Equal(ping[:16], PingRequest[:]) || !bytes.Equal(ping[16:], echo[:]) {
		t.Fatal("bad ping encoding")
	}

	res := EncodeStatus(SupplyKeypairResponse, 3)
	want := append(append([]byte{}, SupplyKeypairResponse[:]...), 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if !bytes.Equal(res, want) {
		t.Fatalf("status response %x, want %x", res, want)
	}
	if st, err := DecodeStatus(SupplyKeypairResponse, res); err != nil || st != 3 {
		t.Fatalf("status %d err %v", st, err)
	}
	if _, err := DecodeStatus(AddPskBrokerResponse, res); err == nil {
		t.Fatal("wrong response type accepted")
	}
	if _, err := DecodeStatus(SupplyKeypairResponse, res[:20]); err == nil {
		t.Fatal("short response accepted")
	}
	if len(EncodeEmpty(AddListenSocketRequest)) != 16 {
		t.Fatal("empty request must be just the type")
	}
}
