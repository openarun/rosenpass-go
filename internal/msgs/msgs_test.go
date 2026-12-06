package msgs_test

import "testing"
import "rosenpass-go/internal/msgs"

func TestEnvelopeSizes(t *testing.T) {
	if msgs.InitHelloLen != 1092 {
		t.Fatalf("InitHelloLen=%d want 1092", msgs.InitHelloLen)
	}
	if msgs.RespHelloLen != 1132 {
		t.Fatalf("RespHelloLen=%d want 1132", msgs.RespHelloLen)
	}
	if msgs.InitConfLen != 176 {
		t.Fatalf("InitConfLen=%d want 176", msgs.InitConfLen)
	}
	if msgs.EmptyDataLen != 64 {
		t.Fatalf("EmptyDataLen=%d want 64", msgs.EmptyDataLen)
	}
	if msgs.BiscuitCTLen != 116 {
		t.Fatalf("BiscuitCTLen=%d want 116", msgs.BiscuitCTLen)
	}
}
