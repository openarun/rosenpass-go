package appserver

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"strconv"
)

// hostIDLen is the length of an encoded host identification: socket index
// (4) + IPv6 address (16) + port (2) + IPv6 scope id (4).
const hostIDLen = 4 + 16 + 2 + 4

// EncodeHostID encodes the origin of a datagram, received on the socket with
// index sock, like the Rust SocketBoundEndpoint: socket index (big-endian
// u32), IPv6 address (IPv4 addresses are IPv4-mapped), port (big-endian u16)
// and IPv6 scope id (big-endian u32, zero for IPv4). CryptoServer binds the
// cookies it issues under load to this value.
//
// An IPv6 zone that cannot be resolved to a numeric scope id is an error:
// falling back to scope 0 would let distinct link-local peers collide.
func EncodeHostID(sock int, addr netip.AddrPort) ([]byte, error) {
	buf := make([]byte, hostIDLen)
	binary.BigEndian.PutUint32(buf[0:4], uint32(sock))
	a := addr.Addr()
	ip := a.As16() // IPv4 becomes IPv4-mapped
	copy(buf[4:20], ip[:])
	binary.BigEndian.PutUint16(buf[20:22], addr.Port())
	if a.Is6() && !a.Is4In6() {
		scope, err := scopeID(a.Zone())
		if err != nil {
			return nil, err
		}
		binary.BigEndian.PutUint32(buf[22:26], scope)
	}
	return buf, nil
}

// scopeID resolves an IPv6 zone, a number or an interface name, to a scope id.
func scopeID(zone string) (uint32, error) {
	if zone == "" {
		return 0, nil
	}
	if n, err := strconv.ParseUint(zone, 10, 32); err == nil {
		return uint32(n), nil
	}
	ifi, err := net.InterfaceByName(zone)
	if err != nil {
		return 0, fmt.Errorf("unknown IPv6 zone %q: %w", zone, err)
	}
	return uint32(ifi.Index), nil
}
