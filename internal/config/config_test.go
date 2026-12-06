package config

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestExampleConfigParses(t *testing.T) {
	c, err := Parse([]byte(ExampleConfig))
	if err != nil {
		t.Fatal(err)
	}
	if c.Keypair == nil || c.Keypair.PublicKey != "/path/to/rp-public-key" || c.Keypair.SecretKey != "/path/to/rp-secret-key" {
		t.Fatalf("keypair = %+v", c.Keypair)
	}
	if c.Verbosity != Verbose || len(c.Listen) != 0 {
		t.Fatalf("verbosity/listen = %v %v", c.Verbosity, c.Listen)
	}
	if len(c.Peers) != 1 {
		t.Fatalf("peers = %d", len(c.Peers))
	}
	p := c.Peers[0]
	if p.PublicKey != "/path/to/rp-peer-public-key" || *p.Endpoint != "127.0.0.1:9998" ||
		*p.KeyOut != "/path/to/rp-key-out.txt" || p.ProtocolVersion != V02 || p.WG != nil || p.PreSharedKey != nil {
		t.Fatalf("peer = %+v", p)
	}
}

func TestAllKeys(t *testing.T) {
	c, err := Parse([]byte(`
public_key = "/my/pk"
secret_key = "/my/sk"
listen = ["0.0.0.0:9999", "[::1]:1234"]
verbosity = "Quiet"

[[peers]]
public_key = "/peer/pk"
endpoint = "peer.test:9999"
pre_shared_key = "/peer/psk"
key_out = "/peer/out"
protocol_version = "V03"
device = "wg0"
peer = "hSDwCYkwp1R0i33ctD73Wg2/Og0mOBr066SpjqqbTmo="
our_wg_pubkey = "hSDwCYkwp1R0i33ctD73Wg2/Og0mOBr066SpjqqbTmo="
extra_params = ["persistent-keepalive", "25"]
osk_organization = "myorg.com"
osk_label = ["My Custom Messenger app"]
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Listen) != 2 || c.Listen[1].String() != "[::1]:1234" {
		t.Fatalf("listen = %v", c.Listen)
	}
	p := c.Peers[0]
	if p.ProtocolVersion != V03 || p.WG == nil || p.WG.Device != "wg0" ||
		!reflect.DeepEqual(p.WG.ExtraParams, []string{"persistent-keepalive", "25"}) || p.WG.OurWGPubkey == nil {
		t.Fatalf("peer = %+v", p)
	}
	org, label, ok, err := p.OskOrgAndLabel()
	if err != nil || !ok || org != "myorg.com" || !reflect.DeepEqual(label, []string{"My Custom Messenger app"}) {
		t.Fatalf("osk = %q %v %v %v", org, label, ok, err)
	}

	// Round trip.
	data, err := c.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	c2, err := Parse(data)
	if err != nil {
		t.Fatalf("reparse: %v\n%s", err, data)
	}
	c2.ConfigFilePath = c.ConfigFilePath
	if !reflect.DeepEqual(c, c2) {
		t.Fatalf("round trip mismatch:\n%+v\n%+v\n%s", c, c2, data)
	}
}

func TestMarshalEmpty(t *testing.T) {
	data, err := New(nil).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	want := "listen = []\nverbosity = 'Quiet'\npeers = []\n"
	if string(data) != want {
		t.Fatalf("got %q, want %q", data, want)
	}
	data, err = New(&Keypair{PublicKey: "/my/pk", SecretKey: "/my/sk"}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "public_key = '/my/pk'\nsecret_key = '/my/sk'\nlisten = []\n") {
		t.Fatalf("got %q", data)
	}
}

func TestParseErrors(t *testing.T) {
	const peer = "\n[[peers]]\npublic_key = \"x\"\n"
	cases := []struct{ name, toml, want string }{
		{"unknown top-level", "listen = []\npeers = []\nbogus = 1\n", "bogus"},
		{"unknown peer key", "listen = []\n[[peers]]\npublic_key = \"x\"\nbogus = 1\n", "bogus"},
		{"missing listen", "peers = []\n", "missing field `listen`"},
		{"missing peers", "listen = []\n", "missing field `peers`"},
		{"missing peer public_key", "listen = []\n[[peers]]\nendpoint = \"x:1\"\n", "missing field `public_key`"},
		{"only public_key", "public_key = \"a\"\nlisten = []\npeers = []\n", "missing field `secret_key`"},
		{"only secret_key", "secret_key = \"a\"\nlisten = []\npeers = []\n", "missing field `public_key`"},
		{"bad verbosity", "listen = []\npeers = []\nverbosity = \"Loud\"\n", "unknown variant"},
		{"bad protocol version", "listen = []\n[[peers]]\npublic_key = \"x\"\nprotocol_version = \"V01\"\n", "unknown variant"},
		{"bad listen", "listen = [\"nonsense\"]\npeers = []\n", "invalid socket address"},
		{"wg without peer", "listen = []" + peer + "device = \"wg0\"\n", "missing field `peer`"},
		{"wg without device", "listen = []" + peer + "peer = \"abc\"\n", "missing field `device`"},
		{"extra_params alone", "listen = []" + peer + "extra_params = []\n", "missing field `device`"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.toml))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func testHome(t *testing.T) string {
	t.Helper()
	// Windows UserHomeDir uses USERPROFILE (HOME is ignored); Unix uses HOME.
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", `C:\home\dummy`)
	} else {
		t.Setenv("HOME", "/home/dummy")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Fatalf("UserHomeDir: %q %v", home, err)
	}
	return strings.TrimRight(home, "/")
}

func TestResolveTilde(t *testing.T) {
	home := testHome(t)
	cases := map[string]string{
		"~/foo.toml":     home + "/foo.toml",
		"~//foo":         home + "/foo",
		"~/../other/foo": home + "/../other/foo",
		"~":              home,
		"~foo/bar":       "~foo/bar",
		".~/foo":         ".~/foo",
		"relative/path":  "relative/path",
		"":               "",
	}
	if runtime.GOOS == "windows" {
		// Backslash is a separator: ~\foo expands. Absolute paths stay put.
		cases[`~\foo`] = home + "/foo"
		cases[`C:\~/foo.toml`] = `C:\~/foo.toml`
	} else {
		cases[`~\foo`] = `~\foo`
		cases["/~/foo.toml"] = "/~/foo.toml"
	}
	for in, want := range cases {
		got, err := ResolveTilde(in)
		if err != nil || got != want {
			t.Errorf("ResolveTilde(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestLoadResolvesTilde(t *testing.T) {
	home := testHome(t)
	path := filepath.Join(t.TempDir(), "c.toml")
	os.WriteFile(path, []byte(`
public_key = "~/pk"
secret_key = "~/sk"
listen = []
[[peers]]
public_key = "~/peer"
pre_shared_key = "~/psk"
key_out = "~/out"
`), 0o600)
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	p := c.Peers[0]
	if c.Keypair.PublicKey != home+"/pk" || p.PublicKey != home+"/peer" ||
		*p.PreSharedKey != home+"/psk" || *p.KeyOut != home+"/out" || c.ConfigFilePath != path {
		t.Fatalf("not resolved: %+v %+v", c.Keypair, p)
	}
}

func split(s string) []string { return strings.Split(s, " ") }

func TestParseArgsMultiplePeers(t *testing.T) {
	c, err := ParseArgs(split("public-key /my/public-key secret-key /my/secret-key verbose "+
		"peer public-key /peer-a/public-key endpoint peer.test:9999 outfile /peer-a/rp-out "+
		"peer public-key /peer-b/public-key outfile /peer-b/rp-out"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if *c.Keypair != (Keypair{PublicKey: "/my/public-key", SecretKey: "/my/secret-key"}) {
		t.Fatalf("keypair = %+v", c.Keypair)
	}
	if c.Verbosity != Verbose || len(c.Listen) != 0 || len(c.Peers) != 2 {
		t.Fatalf("config = %+v", c)
	}
	a, b := c.Peers[0], c.Peers[1]
	if a.PublicKey != "/peer-a/public-key" || *a.Endpoint != "peer.test:9999" || *a.KeyOut != "/peer-a/rp-out" || a.ProtocolVersion != V02 {
		t.Fatalf("peer a = %+v", a)
	}
	if b.PublicKey != "/peer-b/public-key" || b.Endpoint != nil || *b.KeyOut != "/peer-b/rp-out" {
		t.Fatalf("peer b = %+v", b)
	}
}

func TestParseArgsFull(t *testing.T) {
	c, err := ParseArgs(split("public-key pk private-key sk listen 127.0.0.1:1 listen [::1]:2 "+
		"peer public-key p1 endpoint 127.0.0.1:3 preshared-key psk outfile out "+
		"wireguard wg0 WGKEY persistent-keepalive 25 public-key outfile "+
		"peer public-key p2"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Listen) != 2 || c.Keypair.SecretKey != "sk" {
		t.Fatalf("config = %+v", c)
	}
	p := c.Peers[0]
	if *p.PreSharedKey != "psk" || p.WG == nil || p.WG.Device != "wg0" || p.WG.Peer != "WGKEY" ||
		!reflect.DeepEqual(p.WG.ExtraParams, []string{"persistent-keepalive", "25", "public-key", "outfile"}) {
		t.Fatalf("peer 0 = %+v wg=%+v", p, p.WG)
	}
	if c.Peers[1].PublicKey != "p2" {
		t.Fatalf("peer 1 = %+v", c.Peers[1])
	}
}

func TestParseArgsErrors(t *testing.T) {
	for _, tc := range []struct{ args, want string }{
		{"bogus", "unrecognised argument bogus"},
		{"public-key a public-key b", "public-key was already set"},
		{"secret-key a secret-key b", "secret-key was already set"},
		{"secret-key s peer public-key p", "public-key file must be set"},
		{"public-key p peer public-key p", "secret-key file must be set"},
		{"public-key a secret-key b peer public-key x public-key y", "public-key was already set"},
		{"public-key a secret-key b peer endpoint x endpoint y", "endpoint was already set"},
		{"public-key a secret-key b peer outfile x outfile y", "outfile was already set"},
		{"public-key a secret-key b peer bogus", "unrecognised argument bogus"},
	} {
		_, err := ParseArgs(split(tc.args), nil)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("ParseArgs(%q) err = %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestDecodeWGPubkey(t *testing.T) {
	const valid = "hSDwCYkwp1R0i33ctD73Wg2/Og0mOBr066SpjqqbTmo="
	if _, err := DecodeWGPubkeyB64(valid); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeWGPubkeyB64("hSDwCYkwp1R0i33ctD73Wg2/Og0mOBr066SpjqqbTg=="); err == nil ||
		!strings.Contains(err.Error(), "expected 32 bytes, got 31 bytes") {
		t.Fatalf("short key err = %v", err)
	}
	if _, err := DecodeWGPubkeyB64("hSDwCYkwp1R0i33ctD73Wg2/Og0mOBr066SpjqqbTmoA"); err == nil {
		t.Fatal("too long key accepted")
	}
}

func TestOskLabelValidation(t *testing.T) {
	org, label := "o", []string{"l"}
	for _, tc := range []struct {
		p       Peer
		wantErr bool
	}{
		{Peer{}, false},
		{Peer{OskOrganization: &org, OskLabel: &label}, false},
		{Peer{OskOrganization: &org}, true},
		{Peer{OskLabel: &label}, true},
	} {
		if _, _, _, err := tc.p.OskOrgAndLabel(); (err != nil) != tc.wantErr {
			t.Errorf("%+v: err = %v", tc.p, err)
		}
	}
}

func TestAPIConfig(t *testing.T) {
	c, err := Parse([]byte(`
listen = []
peers = []

[api]
listen_path = ["/run/rp/api.sock", "/tmp/x.sock"]
listen_fd = [3]
stream_fd = [4, 5]
`))
	if err != nil {
		t.Fatal(err)
	}
	want := API{ListenPath: []string{"/run/rp/api.sock", "/tmp/x.sock"}, ListenFD: []int{3}, StreamFD: []int{4, 5}}
	if !reflect.DeepEqual(c.API, want) || c.API.CountSources() != 5 || !c.API.HasSources() {
		t.Fatalf("api = %+v", c.API)
	}
	// Keypair-less config is useful with API sources.
	if c.Keypair != nil {
		t.Fatal("unexpected keypair")
	}
	if err := c.CheckUsefulness(); err != nil {
		t.Fatal(err)
	}

	// Round trip.
	data, err := c.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	c2, err := Parse(data)
	if err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	if !reflect.DeepEqual(c2.API, want) {
		t.Fatalf("round trip: %+v\n%s", c2.API, data)
	}

	// Single keys are fine, unknown keys and negative descriptors are not.
	if c, err := Parse([]byte("listen = []\npeers = []\n[api]\nlisten_path = [\"/a\"]\n")); err != nil || len(c.API.ListenPath) != 1 {
		t.Fatalf("partial api table: %v", err)
	}
	for _, bad := range []string{
		"listen = []\npeers = []\n[api]\nlisten_pat = []\n",
		"listen = []\npeers = []\n[api]\nstream_fd = [-1]\n",
	} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestAPIConfigOmittedWhenUnused(t *testing.T) {
	data, err := New(nil).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "api") {
		t.Fatalf("unused API configuration is written:\n%s", data)
	}
}

func TestCheckUsefulness(t *testing.T) {
	c := New(nil)
	if err := c.CheckUsefulness(); err == nil {
		t.Fatal("no keypair and no API must be rejected")
	}
	c.API.StreamFD = []int{3}
	if err := c.CheckUsefulness(); err != nil {
		t.Fatal(err)
	}
	c = New(&Keypair{PublicKey: "a", SecretKey: "b"})
	if err := c.CheckUsefulness(); err != nil {
		t.Fatal(err)
	}
}
