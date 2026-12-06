package broker

import (
	"bytes"
	"errors"
	"testing"
)

func TestSetPskRequestWireBytes(t *testing.T) {
	var psk, peer [KeyLen]byte
	for i := range psk {
		psk[i] = 0xA0 + byte(i)
		peer[i] = byte(i)
	}
	got, err := EncodeSetPskRequest(PeerConfig{Interface: "wg0", PeerID: peer}, &psk)
	if err != nil {
		t.Fatal(err)
	}

	// 1 type + 3 reserved + 32 psk + 32 peer id + 1 iface size + 255 iface buffer
	want := make([]byte, 0, 324)
	want = append(want, 0x01, 0, 0, 0)
	want = append(want, psk[:]...)
	want = append(want, peer[:]...)
	want = append(want, 3)
	want = append(want, 'w', 'g', '0')
	want = append(want, make([]byte, 255-3)...)
	if len(want) != SetPskRequestLen || SetPskRequestLen != 324 {
		t.Fatalf("test bug: %d", len(want))
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("request bytes\n%x\nwant\n%x", got, want)
	}

	cfg, psk2, err := DecodeSetPskRequest(got)
	if err != nil || cfg.Interface != "wg0" || cfg.PeerID != peer || psk2 != psk {
		t.Fatalf("decode: %+v %v", cfg, err)
	}
}

func TestSetPskRequestLimits(t *testing.T) {
	var psk [KeyLen]byte
	long := string(bytes.Repeat([]byte{'a'}, 255))
	if _, err := EncodeSetPskRequest(PeerConfig{Interface: long}, &psk); err != nil {
		t.Fatalf("255 byte interface must fit: %v", err)
	}
	if _, err := EncodeSetPskRequest(PeerConfig{Interface: long + "a"}, &psk); err == nil {
		t.Fatal("256 byte interface accepted")
	}

	good, _ := EncodeSetPskRequest(PeerConfig{Interface: "wg0"}, &psk)
	if _, _, err := DecodeSetPskRequest(good[:len(good)-1]); err == nil {
		t.Fatal("short request accepted")
	}
	if _, _, err := DecodeSetPskRequest(append(append([]byte{}, good...), 0)); err == nil {
		t.Fatal("long request accepted")
	}
	bad := append([]byte{}, good...)
	bad[0] = 2
	if _, _, err := DecodeSetPskRequest(bad); err == nil {
		t.Fatal("wrong message type accepted")
	}
	bad = append([]byte{}, good...)
	bad[4+32+32+1] = 0xff // iface_buf[0], invalid UTF-8
	bad[4+32+32] = 1
	if _, _, err := DecodeSetPskRequest(bad); err == nil {
		t.Fatal("invalid utf-8 interface accepted")
	}
}

func TestSetPskResponse(t *testing.T) {
	for code := byte(0); code <= 3; code++ {
		b := EncodeSetPskResponse(code)
		if !bytes.Equal(b, []byte{1, 0, 0, 0, code}) || len(b) != SetPskResponseLen {
			t.Fatalf("bytes %x", b)
		}
		got, err := DecodeSetPskResponse(b)
		if err != nil || got != code {
			t.Fatalf("code %d: %d %v", code, got, err)
		}
	}
	for _, b := range [][]byte{{1, 0, 0, 0, 4}, {1, 0, 0, 0}, {2, 0, 0, 0, 0}, {1, 0, 0, 0, 0, 0}} {
		if _, err := DecodeSetPskResponse(b); err == nil {
			t.Fatalf("%x accepted", b)
		}
	}
	if !errors.Is(ReturnCodeToError(ReturnNoSuchPeer), ErrNoSuchPeer) || ReturnCodeToError(ReturnSuccess) != nil {
		t.Fatal("return code mapping")
	}
	if ErrorToReturnCode(ErrNoSuchInterface) != ReturnNoSuchInterface || ErrorToReturnCode(errors.New("x")) != ReturnInternalError {
		t.Fatal("error mapping")
	}
}
