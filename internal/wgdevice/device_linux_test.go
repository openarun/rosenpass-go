//go:build linux

package wgdevice

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

// TestCreateDevice needs CAP_NET_ADMIN and the wireguard kernel module; it
// is skipped otherwise.
func TestCreateDevice(t *testing.T) {
	const name = "rptest0"
	d, err := Create(name)
	if err != nil {
		if os.Geteuid() != 0 || errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) ||
			errors.Is(err, syscall.EOPNOTSUPP) || errors.Is(err, syscall.ENOTSUP) {
			t.Skipf("cannot create WireGuard devices here: %v", err)
		}
		t.Fatal(err)
	}
	defer d.Close()

	if d.Name() != name {
		t.Errorf("name = %q", d.Name())
	}
	if _, err := Create(name); err == nil {
		t.Error("creating a device twice must fail")
	}

	var sk [KeyLen]byte
	sk[0] = 1
	port := uint16(51999)
	if err := d.SetPrivateKeyAndListenPort(&sk, &port); err != nil {
		t.Fatal(err)
	}
	if err := d.AddIPAddress("10.123.0.1/24"); err != nil {
		t.Fatal(err)
	}
	if err := d.ReplaceRoute("10.124.0.0/16"); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
}
