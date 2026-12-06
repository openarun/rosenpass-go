//go:build linux

package wgdevice

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"

	"github.com/vishvananda/netlink"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// Supported reports whether Create can work on this operating system.
const Supported = true

type linuxDevice struct {
	name  string
	index int
	link  netlink.Link
}

// Create adds a WireGuard link called name (`ip link add NAME type
// wireguard`) and sets it up (`ip link set dev NAME up`). It fails if a
// device of that name exists already. It needs CAP_NET_ADMIN.
func Create(name string) (Device, error) {
	if _, err := netlink.LinkByName(name); err == nil {
		return nil, fmt.Errorf("Trying to create a network device for Rosenpass under the name %q, "+
			"but at least one device under the name already exists.", name)
	} else if !isLinkNotFound(err) {
		return nil, err
	}

	if err := netlink.LinkAdd(&netlink.Wireguard{LinkAttrs: netlink.LinkAttrs{Name: name}}); err != nil {
		return nil, fmt.Errorf("could not create WireGuard device %q: %w", name, err)
	}
	slog.Info("Created network device!")

	link, err := netlink.LinkByName(name)
	if err != nil {
		return nil, fmt.Errorf("created a network device for Rosenpass under the name %q, "+
			"but could not look it up again: %w", name, err)
	}
	d := &linuxDevice{name: name, index: link.Attrs().Index, link: link}
	if err := netlink.LinkSetUp(link); err != nil {
		d.Close()
		return nil, fmt.Errorf("could not bring up device %q: %w", name, err)
	}
	return d, nil
}

func isLinkNotFound(err error) bool {
	var nf netlink.LinkNotFoundError
	return errors.As(err, &nf)
}

func (d *linuxDevice) Name() string { return d.name }

func (d *linuxDevice) SetPrivateKeyAndListenPort(sk *[KeyLen]byte, port *uint16) error {
	client, err := wgctrl.New()
	if err != nil {
		return fmt.Errorf("could not open WireGuard netlink: %w", err)
	}
	defer client.Close()

	key := wgtypes.Key(*sk)
	cfg := wgtypes.Config{PrivateKey: &key}
	if port != nil {
		p := int(*port)
		cfg.ListenPort = &p
	}
	if err := client.ConfigureDevice(d.name, cfg); err != nil {
		return fmt.Errorf("could not configure WireGuard device %q: %w", d.name, err)
	}
	return nil
}

// withPrefix adds a host prefix to a bare IP address.
func withPrefix(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "/") {
		return s
	}
	if ip := net.ParseIP(s); ip != nil {
		if ip.To4() != nil {
			return s + "/32"
		}
		return s + "/128"
	}
	return s
}

func (d *linuxDevice) AddIPAddress(addr string) error {
	a, err := netlink.ParseAddr(withPrefix(addr))
	if err != nil {
		return fmt.Errorf("invalid address %q: %w", addr, err)
	}
	if err := netlink.AddrAdd(d.link, a); err != nil {
		return fmt.Errorf("could not add address %q to %q: %w", addr, d.name, err)
	}
	return nil
}

func (d *linuxDevice) ReplaceRoute(network string) error {
	_, dst, err := net.ParseCIDR(withPrefix(network))
	if err != nil {
		return fmt.Errorf("invalid route %q: %w", network, err)
	}
	route := &netlink.Route{LinkIndex: d.index, Dst: dst, Scope: netlink.SCOPE_LINK}
	if err := netlink.RouteReplace(route); err != nil {
		return fmt.Errorf("could not route %q over %q: %w", network, d.name, err)
	}
	return nil
}

func (d *linuxDevice) Close() error {
	err := netlink.LinkDel(d.link)
	if err != nil && !isLinkNotFound(err) && !errors.Is(err, errNoDevice) {
		slog.Warn("Could not remove network device", "device", d.name, "err", err)
		return err
	}
	slog.Debug("Erased network interface!")
	return nil
}
