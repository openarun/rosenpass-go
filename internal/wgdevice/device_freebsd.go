//go:build freebsd

package wgdevice

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net"
	"os/exec"
	"strconv"
	"strings"
)

// Supported reports whether Create can work on this operating system.
const Supported = true

// The FreeBSD implementation drives ifconfig(8), route(8) and wg(8). It has
// not been exercised as much as the netlink implementation on Linux.
type freebsdDevice struct{ name string }

func run(stdin []byte, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(out.String()))
	}
	return nil
}

// Create runs `ifconfig wg create name NAME` and `ifconfig NAME up`.
func Create(name string) (Device, error) {
	if exec.Command("ifconfig", name).Run() == nil {
		return nil, fmt.Errorf("Trying to create a network device for Rosenpass under the name %q, "+
			"but at least one device under the name already exists.", name)
	}
	if err := run(nil, "ifconfig", "wg", "create", "name", name); err != nil {
		return nil, fmt.Errorf("could not create WireGuard device %q: %w", name, err)
	}
	slog.Info("Created network device!")
	d := &freebsdDevice{name: name}
	if err := run(nil, "ifconfig", name, "up"); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

func (d *freebsdDevice) Name() string { return d.name }

func (d *freebsdDevice) SetPrivateKeyAndListenPort(sk *[KeyLen]byte, port *uint16) error {
	args := []string{"set", d.name, "private-key", "/dev/stdin"}
	if port != nil {
		args = append(args, "listen-port", strconv.Itoa(int(*port)))
	}
	return run([]byte(base64.StdEncoding.EncodeToString(sk[:])), "wg", args...)
}

func family(s string) string {
	host, _, _ := strings.Cut(s, "/")
	if ip := net.ParseIP(host); ip != nil && ip.To4() == nil {
		return "inet6"
	}
	return "inet"
}

func (d *freebsdDevice) AddIPAddress(addr string) error {
	addr = strings.TrimSpace(addr)
	return run(nil, "ifconfig", d.name, family(addr), addr, "alias")
}

func (d *freebsdDevice) ReplaceRoute(network string) error {
	network = strings.TrimSpace(network)
	fam := "-" + family(network)
	if err := run(nil, "route", "-n", "add", fam, network, "-interface", d.name); err == nil {
		return nil
	}
	return run(nil, "route", "-n", "change", fam, network, "-interface", d.name)
}

func (d *freebsdDevice) Close() error {
	if err := run(nil, "ifconfig", d.name, "destroy"); err != nil {
		slog.Warn("Could not remove network device", "device", d.name, "err", err)
		return err
	}
	return nil
}
