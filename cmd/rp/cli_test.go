package main

import (
	"io"
	"net/netip"
	"strings"
	"testing"

	"rosenpass-go/internal/config"
)

func parse(t *testing.T, args ...string) (*cli, error) {
	t.Helper()
	return parseCLI(append([]string{"rp"}, args...), io.Discard)
}

func mustParse(t *testing.T, args ...string) *cli {
	t.Helper()
	c, err := parse(t, args...)
	if err != nil {
		t.Fatalf("parse %v: %v", args, err)
	}
	return c
}

func TestBareErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"verbose"},
		{"thiscommanddoesntexist"},
		{"thiscommanddoesntexist", "genkey", "./fakedir/"},
		{"genkey", "a", "genkey", "b"},
		{"genkey", "a", "pubkey", "b", "c"},
	} {
		if _, err := parse(t, args...); err == nil {
			t.Errorf("%v: expected error", args)
		}
	}
}

func TestErrorTextHasUsage(t *testing.T) {
	_, err := parse(t, "pubkey", "./fakedir")
	if err == nil || !strings.Contains(err.Error(), "Required positional argument: PUBLIC_KEYS_DIR\nUsage: rp pubkey PRIVATE_KEYS_DIR PUBLIC_KEYS_DIR") {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = parse(t)
	if err == nil || !strings.Contains(err.Error(), "No command supplied\nUsage: rp [verbose] genkey|pubkey|exchange|exchange-config [ARGS]...") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseGenKey(t *testing.T) {
	if _, err := parse(t, "genkey"); err == nil {
		t.Error("genkey without dir must fail")
	}
	c := mustParse(t, "genkey", "./fakedir")
	if c.verbose {
		t.Error("verbose set")
	}
	if got := c.command.(genKeyCmd).privateKeysDir; got != "./fakedir" {
		t.Errorf("dir = %q", got)
	}
}

func TestVerboseAnywhere(t *testing.T) {
	for _, args := range [][]string{
		{"verbose", "genkey", "d"},
		{"genkey", "d", "verbose"},
	} {
		if !mustParse(t, args...).verbose {
			t.Errorf("%v: verbose not set", args)
		}
	}
}

func TestExplainIsIgnored(t *testing.T) {
	var sb strings.Builder
	c, err := parseCLI([]string{"rp", "explain", "genkey", "d"}, &sb)
	if err != nil || c.command == nil {
		t.Fatalf("err=%v", err)
	}
	if !strings.Contains(sb.String(), "explain argument is no longer supported") {
		t.Errorf("no warning: %q", sb.String())
	}
}

func TestParsePubKey(t *testing.T) {
	if _, err := parse(t, "pubkey"); err == nil {
		t.Error("pubkey without args must fail")
	}
	if _, err := parse(t, "pubkey", "./fakedir"); err == nil {
		t.Error("pubkey with one arg must fail")
	}
	cmd := mustParse(t, "pubkey", "./fakedir", "./fakedir2").command.(pubKeyCmd)
	if cmd.privateKeysDir != "./fakedir" || cmd.publicKeysDir != "./fakedir2" {
		t.Errorf("got %+v", cmd)
	}
}

func TestExchangeConfigAndHelp(t *testing.T) {
	if _, err := parse(t, "exchange-config"); err == nil {
		t.Error("exchange-config without file must fail")
	}
	if got := mustParse(t, "exchange-config", "f.toml").command.(exchangeConfigCmd).configFile; got != "f.toml" {
		t.Errorf("file = %q", got)
	}
	if _, ok := mustParse(t, "help").command.(helpCmd); !ok {
		t.Error("help not parsed")
	}
}

func TestExchangeErrors(t *testing.T) {
	for _, args := range [][]string{
		{"exchange"},
		{"exchange", "./fakedir", "notarealoption"},
		{"exchange", "./fakedir", "listen"},
		{"exchange", "./fakedir", "listen", "notarealip"},
		{"exchange", "./fakedir", "dev"},
		{"exchange", "./fakedir", "ip"},
		{"exchange", "./fakedir", "peer"},
		{"exchange", "./fakedir", "peer", "d", "endpoint"},
		{"exchange", "./fakedir", "peer", "d", "endpoint", "nope"},
		{"exchange", "./fakedir", "peer", "d", "persistent-keepalive"},
		{"exchange", "./fakedir", "peer", "d", "persistent-keepalive", "x"},
		{"exchange", "./fakedir", "peer", "d", "allowed-ips"},
		{"exchange", "./fakedir", "peer", "d", "bogus"},
	} {
		if _, err := parse(t, args...); err == nil {
			t.Errorf("%v: expected error", args)
		}
	}
}

func TestExchangeSimple(t *testing.T) {
	o := mustParse(t, "exchange", "./fakedir").command.(exchangeCmd).options
	if o.PrivateKeysDir != "./fakedir" || o.Dev != nil || o.Listen != nil || len(o.Peers) != 0 {
		t.Errorf("got %+v", o)
	}

	o = mustParse(t, "exchange", "./fakedir", "dev", "devname", "ip", "10.0.0.1/24", "listen", "127.0.0.1:1234").command.(exchangeCmd).options
	if o.Dev == nil || *o.Dev != "devname" || o.IP == nil || *o.IP != "10.0.0.1/24" ||
		o.Listen == nil || *o.Listen != netip.MustParseAddrPort("127.0.0.1:1234") || len(o.Peers) != 0 {
		t.Errorf("got %+v", o)
	}
}

func TestExchangePeers(t *testing.T) {
	c := mustParse(t, "verbose", "exchange", "./fakedir", "dev", "devname", "listen", "127.0.0.1:1234",
		"peer", "./fakedir2", "endpoint", "127.0.0.1:2345", "persistent-keepalive", "15",
		"allowed-ips", "123.234.11.0/24,1.1.1.0/24",
		"peer", "./fakedir3", "endpoint", "[::1]:5432", "persistent-keepalive", "30")
	if !c.verbose {
		t.Error("verbose not set")
	}
	o := c.command.(exchangeCmd).options
	if len(o.Peers) != 2 {
		t.Fatalf("peers = %d", len(o.Peers))
	}

	p := o.Peers[0]
	if p.PublicKeysDir != "./fakedir2" || *p.Endpoint != netip.MustParseAddrPort("127.0.0.1:2345") ||
		*p.PersistentKeepalive != 15 || *p.AllowedIPs != "123.234.11.0/24,1.1.1.0/24" ||
		p.ProtocolVersion != config.V02 {
		t.Errorf("peer 0 = %+v", p)
	}
	p = o.Peers[1]
	if p.PublicKeysDir != "./fakedir3" || *p.Endpoint != netip.MustParseAddrPort("[::1]:5432") ||
		*p.PersistentKeepalive != 30 || p.AllowedIPs != nil {
		t.Errorf("peer 1 = %+v", p)
	}
}
