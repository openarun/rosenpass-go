package main

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"rosenpass-go/internal/broker"
	"rosenpass-go/internal/config"
	"rosenpass-go/internal/wgdevice"
)

func TestParseExchangeConfig(t *testing.T) {
	o, err := parseExchangeConfig([]byte(`
verbose = true
private_keys_dir = "/keys/private"
dev = "rp0"
ip = "10.0.0.1/24"
listen = "0.0.0.0:9999"

[[peers]]
public_keys_dir = "/keys/peer"
endpoint = "192.0.2.1:9999"
persistent_keepalive = 25
allowed_ips = "10.0.0.2/32,10.1.0.0/16"
protocol_version = "V03"

[[peers]]
public_keys_dir = "/keys/peer2"
`))
	if err != nil {
		t.Fatal(err)
	}
	if !o.Verbose || o.PrivateKeysDir != "/keys/private" || *o.Dev != "rp0" || *o.IP != "10.0.0.1/24" ||
		*o.Listen != netip.MustParseAddrPort("0.0.0.0:9999") || len(o.Peers) != 2 {
		t.Fatalf("options = %+v", o)
	}
	p := o.Peers[0]
	if p.PublicKeysDir != "/keys/peer" || *p.Endpoint != netip.MustParseAddrPort("192.0.2.1:9999") ||
		*p.PersistentKeepalive != 25 || *p.AllowedIPs != "10.0.0.2/32,10.1.0.0/16" || p.ProtocolVersion != config.V03 {
		t.Errorf("peer 0 = %+v", p)
	}
	p = o.Peers[1]
	if p.Endpoint != nil || p.PersistentKeepalive != nil || p.AllowedIPs != nil || p.ProtocolVersion != config.V02 {
		t.Errorf("peer 1 = %+v", p)
	}
}

func TestParseExchangeConfigErrors(t *testing.T) {
	for name, text := range map[string]string{
		"no private dir":  `verbose = false`,
		"unknown field":   "private_keys_dir = \"x\"\nbogus = 1",
		"unknown peer":    "private_keys_dir = \"x\"\n[[peers]]\npublic_keys_dir = \"y\"\nbogus = 1",
		"bad listen":      "private_keys_dir = \"x\"\nlisten = \"nope\"",
		"bad endpoint":    "private_keys_dir = \"x\"\n[[peers]]\npublic_keys_dir = \"y\"\nendpoint = \"nope\"",
		"bad version":     "private_keys_dir = \"x\"\n[[peers]]\npublic_keys_dir = \"y\"\nprotocol_version = \"V01\"",
		"no peer dir":     "private_keys_dir = \"x\"\n[[peers]]\nendpoint = \"1.2.3.4:5\"",
		"bad toml syntax": "private_keys_dir = ",
	} {
		if _, err := parseExchangeConfig([]byte(text)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestExchangeRefusedWithoutDeviceSupport(t *testing.T) {
	if wgdevice.Supported {
		t.Skip("system supports WireGuard devices")
	}
	for _, args := range [][]string{
		{"rp", "exchange", "/nonexistent"},
		{"rp", "exchange-config", "/nonexistent.toml"},
	} {
		err := run(context.Background(), args, os.Stdout, os.Stderr, systemDeps())
		if err == nil || !strings.Contains(err.Error(), "not supported on "+runtime.GOOS) {
			t.Errorf("%v: err = %v", args, err)
		}
	}
}

// ---- smoke test with a fake device ------------------------------------------

type fakeDevice struct {
	mu      sync.Mutex
	name    string
	closed  bool
	port    *uint16
	ips     []string
	routes  []string
	hasKey  bool
	keyCopy [32]byte
}

func (d *fakeDevice) Name() string { return d.name }
func (d *fakeDevice) SetPrivateKeyAndListenPort(sk *[32]byte, port *uint16) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.hasKey, d.keyCopy, d.port = true, *sk, port
	return nil
}
func (d *fakeDevice) AddIPAddress(a string) error { d.ips = append(d.ips, a); return nil }
func (d *fakeDevice) ReplaceRoute(n string) error { d.routes = append(d.routes, n); return nil }
func (d *fakeDevice) Close() error                { d.mu.Lock(); d.closed = true; d.mu.Unlock(); return nil }

type pskCall struct {
	cfg broker.PeerConfig
	psk [32]byte
}

type fakeBroker struct {
	calls chan pskCall
}

func (b *fakeBroker) SetPSK(cfg broker.PeerConfig, psk *[32]byte) error {
	b.calls <- pskCall{cfg, *psk}
	return nil
}

func freeUDPPort(t *testing.T) uint16 {
	t.Helper()
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return uint16(c.LocalAddr().(*net.UDPAddr).Port)
}

// TestExchangeSmoke runs two rp instances against each other on localhost
// with a fake WireGuard device and broker. It needs no privileges.
func TestExchangeSmoke(t *testing.T) {
	for _, version := range []string{"V02", "V03"} {
		t.Run(version, func(t *testing.T) { exchangeSmoke(t, version) })
	}
}

func exchangeSmoke(t *testing.T, version string) {
	root := t.TempDir()
	privA, pubA := filepath.Join(root, "a-private"), filepath.Join(root, "a-public")
	privB, pubB := filepath.Join(root, "b-private"), filepath.Join(root, "b-public")
	// Reuse the shared McEliece key pair as A; generate B (slow).
	if err := os.CopyFS(privA, os.DirFS(sharedKeys(t))); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(privA, 0o700); err != nil {
		t.Fatal(err)
	}
	// CopyFS may widen mode bits under umask; secret loads refuse that.
	for _, name := range []string{"wgsk", "pqsk"} {
		if err := os.Chmod(filepath.Join(privA, name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []func() error{
		func() error { return genKey(privB, os.Stderr) },
		func() error { return pubKey(privA, pubA) },
		func() error { return pubKey(privB, pubB) },
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}

	portA, portB := freeUDPPort(t), freeUDPPort(t)
	for portB == portA {
		portB = freeUDPPort(t)
	}

	// A is configured by TOML and initiates; B is configured by argv.
	cfgA := filepath.Join(root, "a.toml")
	text := fmt.Sprintf(`
private_keys_dir = %q
dev = "fake-a"
ip = "10.0.0.1/24"
listen = "127.0.0.1:%d"

[[peers]]
public_keys_dir = %q
endpoint = "127.0.0.1:%d"
persistent_keepalive = 25
allowed_ips = "10.0.0.2/32, 10.9.0.0/16"
protocol_version = %q
`, privA, portA, pubB, portB, version)
	if err := os.WriteFile(cfgA, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	argsB := []string{"rp", "exchange", privB, "dev", "fake-b", "listen", fmt.Sprintf("127.0.0.1:%d", portB), "peer", pubA}
	if version == "V03" {
		// The argv frontend has no protocol option, so V03 is checked via TOML only.
		argsB = nil
	}

	devA, devB := &fakeDevice{name: "fake-a"}, &fakeDevice{name: "fake-b"}
	brokerA, brokerB := &fakeBroker{make(chan pskCall, 8)}, &fakeBroker{make(chan pskCall, 8)}
	depsFor := func(d *fakeDevice, b *fakeBroker) exchangeDeps {
		return exchangeDeps{
			createDevice: func(name string) (wgdevice.Device, error) {
				if name != d.name {
					t.Errorf("device name = %q, want %q", name, d.name)
				}
				return d, nil
			},
			broker: b,
		}
	}

	var optsA, optsB *exchangeOptions
	optsA, err := parseExchangeConfig([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if argsB != nil {
		c, err := parseCLI(argsB, os.Stderr)
		if err != nil {
			t.Fatal(err)
		}
		o := c.command.(exchangeCmd).options
		optsB = &o
	} else {
		textB := fmt.Sprintf("private_keys_dir = %q\ndev = \"fake-b\"\nlisten = \"127.0.0.1:%d\"\n[[peers]]\npublic_keys_dir = %q\nprotocol_version = \"V03\"\n", privB, portB, pubA)
		if optsB, err = parseExchangeConfig([]byte(textB)); err != nil {
			t.Fatal(err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	errs := make(chan error, 2)
	go func() { errs <- exchange(ctx, optsB, depsFor(devB, brokerB)) }()
	go func() { errs <- exchange(ctx, optsA, depsFor(devA, brokerA)) }()

	wait := func(b *fakeBroker) pskCall {
		select {
		case c := <-b.calls:
			return c
		case err := <-errs:
			t.Fatalf("exchange returned early: %v", err)
		case <-ctx.Done():
			t.Fatal("timed out waiting for key exchange")
		}
		return pskCall{}
	}
	callA, callB := wait(brokerA), wait(brokerB)

	if callA.psk != callB.psk {
		t.Error("exchanged keys differ")
	}
	if callA.psk == [32]byte{} {
		t.Error("exchanged key is zero")
	}
	if callA.cfg.Interface != "fake-a" || callB.cfg.Interface != "fake-b" {
		t.Errorf("interfaces: %q %q", callA.cfg.Interface, callB.cfg.Interface)
	}
	wantExtra := []string{"endpoint", fmt.Sprintf("127.0.0.1:%d", portB+1), "persistent-keepalive", "25", "allowed-ips", "10.0.0.2/32, 10.9.0.0/16"}
	if fmt.Sprint(callA.cfg.ExtraParams) != fmt.Sprint(wantExtra) {
		t.Errorf("extra params = %q, want %q", callA.cfg.ExtraParams, wantExtra)
	}

	cancel()
	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil {
			t.Errorf("exchange: %v", err)
		}
	}

	for _, d := range []*fakeDevice{devA, devB} {
		d.mu.Lock()
		if !d.hasKey || d.keyCopy == [32]byte{} {
			t.Errorf("%s: no private key set", d.name)
		}
		if !d.closed {
			t.Errorf("%s: device not removed", d.name)
		}
		d.mu.Unlock()
	}
	if devA.port == nil || *devA.port != portA+1 {
		t.Errorf("wg listen port = %v, want %d", devA.port, portA+1)
	}
	if fmt.Sprint(devA.ips) != "[10.0.0.1/24]" {
		t.Errorf("ips = %v", devA.ips)
	}
	if fmt.Sprint(devA.routes) != "[10.0.0.2/32 10.9.0.0/16]" {
		t.Errorf("routes = %v", devA.routes)
	}
}
