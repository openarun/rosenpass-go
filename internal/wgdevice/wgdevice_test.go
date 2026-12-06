package wgdevice

import (
	"strings"
	"testing"
)

func TestUnsupportedError(t *testing.T) {
	msg := (&UnsupportedError{OS: "darwin"}).Error()
	if !strings.Contains(msg, "not supported on darwin") || !strings.Contains(msg, "linux and freebsd") {
		t.Errorf("message = %q", msg)
	}
}
