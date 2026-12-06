// Package wgdevice creates and configures the WireGuard network device used
// by `rp exchange`.
//
// On Linux the device is managed over netlink (rtnetlink for the link,
// addresses and routes; the WireGuard generic netlink family for the private
// key and listen port). On FreeBSD it is managed with ifconfig(8), route(8)
// and wg(8). All other systems refuse to create devices.
package wgdevice

import "fmt"

// KeyLen is the length of a WireGuard key.
const KeyLen = 32

// Device is a WireGuard network device owned by this process. Close removes
// the device again.
type Device interface {
	// Name returns the interface name.
	Name() string
	// SetPrivateKeyAndListenPort assigns the private key and, if port is not
	// nil, the UDP listen port of the device.
	SetPrivateKeyAndListenPort(sk *[KeyLen]byte, port *uint16) error
	// AddIPAddress assigns an address, written as "ip/prefix". A bare IP
	// address gets a host prefix.
	AddIPAddress(addr string) error
	// ReplaceRoute routes the network "ip/prefix" over the device, replacing
	// an existing route.
	ReplaceRoute(network string) error
	// Close removes the device.
	Close() error
}

// UnsupportedError is returned by Create on systems without device support.
type UnsupportedError struct{ OS string }

func (e *UnsupportedError) Error() string {
	return fmt.Sprintf("creating WireGuard devices is not supported on %s: rp exchange only works on linux and freebsd. "+
		"See https://github.com/rosenpass/rosenpass/issues/689 for more information and discussion", e.OS)
}
