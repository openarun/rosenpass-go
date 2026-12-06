// Package config reads, writes and validates the Rosenpass TOML configuration.
//
// The file format is the one of rosenpass-rs (rosenpass/src/config.rs):
// unknown keys are rejected, and the keys are
//
//	public_key, secret_key, listen, verbosity, [api], [[peers]]
//
// with the per-peer keys public_key, endpoint, pre_shared_key, key_out,
// protocol_version, device, peer, our_wg_pubkey, extra_params,
// osk_organization and osk_label. The optional [api] table (the opt-in unix
// socket API, `experiment_api` in rosenpass-rs) has the keys listen_path,
// listen_fd and stream_fd.
package config

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	toml "github.com/pelletier/go-toml/v2"

	"rosenpass-go/internal/keyfile"
)

// Verbosity is the verbosity of the application server.
type Verbosity string

const (
	Quiet   Verbosity = "Quiet"
	Verbose Verbosity = "Verbose"
)

// ProtocolVersion selects the protocol version used with a peer.
type ProtocolVersion string

const (
	V02 ProtocolVersion = "V02"
	V03 ProtocolVersion = "V03"
)

// Keypair is the location of our static key pair.
type Keypair struct {
	PublicKey string
	SecretKey string
}

// WireGuard is the information for supplying exchanged keys to WireGuard.
type WireGuard struct {
	// Device is the WireGuard interface name.
	Device string
	// Peer is the base64 WireGuard public key of the peer.
	Peer string
	// OurWGPubkey is our base64 WireGuard public key (required for V03).
	OurWGPubkey *string
	// ExtraParams are appended to the `wg set` command.
	ExtraParams []string
}

// Peer is the configuration of a single peer.
type Peer struct {
	PublicKey       string
	Endpoint        *string
	PreSharedKey    *string
	KeyOut          *string
	WG              *WireGuard
	ProtocolVersion ProtocolVersion
	OskOrganization *string
	OskLabel        *[]string
}

// API is the configuration of the opt-in unix socket API
// (rosenpass-rs: api::config::ApiConfig).
type API struct {
	// ListenPath are file system paths of unix sockets to create and listen
	// on for API connections.
	ListenPath []string
	// ListenFD are descriptors of already bound and listening unix sockets,
	// handed to this process by its parent.
	ListenFD []int
	// StreamFD are descriptors of already connected unix stream sockets,
	// e.g. one end of a socketpair(2), handed to this process by its parent.
	StreamFD []int
}

// CountSources is the number of API sources configured.
func (a *API) CountSources() int { return len(a.ListenPath) + len(a.ListenFD) + len(a.StreamFD) }

// HasSources reports whether any API source is configured.
func (a *API) HasSources() bool { return a.CountSources() > 0 }

// Rosenpass is the whole configuration.
type Rosenpass struct {
	Keypair   *Keypair
	Listen    []netip.AddrPort
	Verbosity Verbosity
	Peers     []Peer
	// API configures the opt-in unix socket API; it may also be filled from
	// command line flags.
	API API

	// ConfigFilePath is the file this configuration came from. It is not
	// part of the TOML.
	ConfigFilePath string
}

// New returns a minimal configuration with the given key pair (may be nil).
func New(kp *Keypair) *Rosenpass {
	return &Rosenpass{Keypair: kp, Verbosity: Quiet}
}

// ---- TOML representation --------------------------------------------------

type rawConfig struct {
	PublicKey *string    `toml:"public_key,omitempty"`
	SecretKey *string    `toml:"secret_key,omitempty"`
	Listen    *[]string  `toml:"listen"`
	Verbosity *string    `toml:"verbosity,omitempty"`
	API       *rawAPI    `toml:"api,omitempty"`
	Peers     *[]rawPeer `toml:"peers"`
}

// rawAPI is lenient: each key may be left out (rosenpass-rs wants all three).
type rawAPI struct {
	ListenPath []string `toml:"listen_path"`
	ListenFD   []int    `toml:"listen_fd"`
	StreamFD   []int    `toml:"stream_fd"`
}

type rawPeer struct {
	PublicKey       *string   `toml:"public_key"`
	Endpoint        *string   `toml:"endpoint,omitempty"`
	PreSharedKey    *string   `toml:"pre_shared_key,omitempty"`
	KeyOut          *string   `toml:"key_out,omitempty"`
	Device          *string   `toml:"device,omitempty"`
	Peer            *string   `toml:"peer,omitempty"`
	OurWGPubkey     *string   `toml:"our_wg_pubkey,omitempty"`
	ExtraParams     *[]string `toml:"extra_params,omitempty"`
	ProtocolVersion *string   `toml:"protocol_version,omitempty"`
	OskOrganization *string   `toml:"osk_organization,omitempty"`
	OskLabel        *[]string `toml:"osk_label,omitempty"`
}

func missingField(name string) error { return fmt.Errorf("missing field `%s`", name) }

func (r *rawConfig) toConfig() (*Rosenpass, error) {
	c := New(nil)

	switch {
	case r.PublicKey != nil && r.SecretKey != nil:
		c.Keypair = &Keypair{PublicKey: *r.PublicKey, SecretKey: *r.SecretKey}
	case r.PublicKey != nil:
		return nil, missingField("secret_key")
	case r.SecretKey != nil:
		return nil, missingField("public_key")
	}

	if r.Listen == nil {
		return nil, missingField("listen")
	}
	for _, l := range *r.Listen {
		ap, err := netip.ParseAddrPort(l)
		if err != nil {
			return nil, fmt.Errorf("invalid socket address %q in `listen`: %w", l, err)
		}
		c.Listen = append(c.Listen, ap)
	}

	if r.Verbosity != nil {
		switch v := Verbosity(*r.Verbosity); v {
		case Quiet, Verbose:
			c.Verbosity = v
		default:
			return nil, fmt.Errorf("unknown variant `%s`, expected `Quiet` or `Verbose` for `verbosity`", *r.Verbosity)
		}
	}

	if r.API != nil {
		for _, fd := range append(append([]int(nil), r.API.ListenFD...), r.API.StreamFD...) {
			if fd < 0 {
				return nil, fmt.Errorf("invalid file descriptor %d in `api`", fd)
			}
		}
		c.API = API{ListenPath: r.API.ListenPath, ListenFD: r.API.ListenFD, StreamFD: r.API.StreamFD}
	}

	if r.Peers == nil {
		return nil, missingField("peers")
	}
	for i, rp := range *r.Peers {
		p, err := rp.toPeer()
		if err != nil {
			return nil, fmt.Errorf("peers[%d]: %w", i, err)
		}
		c.Peers = append(c.Peers, *p)
	}
	return c, nil
}

func (rp *rawPeer) toPeer() (*Peer, error) {
	if rp.PublicKey == nil {
		return nil, missingField("public_key")
	}
	p := &Peer{
		PublicKey:       *rp.PublicKey,
		Endpoint:        rp.Endpoint,
		PreSharedKey:    rp.PreSharedKey,
		KeyOut:          rp.KeyOut,
		ProtocolVersion: V02,
		OskOrganization: rp.OskOrganization,
		OskLabel:        rp.OskLabel,
	}
	if rp.ProtocolVersion != nil {
		switch v := ProtocolVersion(*rp.ProtocolVersion); v {
		case V02, V03:
			p.ProtocolVersion = v
		default:
			return nil, fmt.Errorf("unknown variant `%s`, expected `V02` or `V03` for `protocol_version`", *rp.ProtocolVersion)
		}
	}
	// The WireGuard extension is in use if any of its keys is present; then
	// device and peer are required.
	if rp.Device != nil || rp.Peer != nil || rp.OurWGPubkey != nil || rp.ExtraParams != nil {
		if rp.Device == nil {
			return nil, missingField("device")
		}
		if rp.Peer == nil {
			return nil, missingField("peer")
		}
		wg := &WireGuard{Device: *rp.Device, Peer: *rp.Peer, OurWGPubkey: rp.OurWGPubkey}
		if rp.ExtraParams != nil {
			wg.ExtraParams = *rp.ExtraParams
		}
		p.WG = wg
	}
	return p, nil
}

func (c *Rosenpass) toRaw() *rawConfig {
	r := &rawConfig{}
	if c.Keypair != nil {
		r.PublicKey = &c.Keypair.PublicKey
		r.SecretKey = &c.Keypair.SecretKey
	}
	listen := make([]string, 0, len(c.Listen))
	for _, a := range c.Listen {
		listen = append(listen, a.String())
	}
	r.Listen = &listen
	v := string(c.Verbosity)
	if v == "" {
		v = string(Quiet)
	}
	r.Verbosity = &v
	// The [api] table is only written when in use, so that configuration files
	// of setups without the API stay free of it.
	if c.API.HasSources() {
		a := c.API
		if a.ListenPath == nil {
			a.ListenPath = []string{}
		}
		if a.ListenFD == nil {
			a.ListenFD = []int{}
		}
		if a.StreamFD == nil {
			a.StreamFD = []int{}
		}
		r.API = &rawAPI{ListenPath: a.ListenPath, ListenFD: a.ListenFD, StreamFD: a.StreamFD}
	}
	peers := make([]rawPeer, 0, len(c.Peers))
	for i := range c.Peers {
		p := &c.Peers[i]
		pv := string(p.ProtocolVersion)
		if pv == "" {
			pv = string(V02)
		}
		rp := rawPeer{
			PublicKey:       &p.PublicKey,
			Endpoint:        p.Endpoint,
			PreSharedKey:    p.PreSharedKey,
			KeyOut:          p.KeyOut,
			ProtocolVersion: &pv,
			OskOrganization: p.OskOrganization,
			OskLabel:        p.OskLabel,
		}
		if p.WG != nil {
			extra := p.WG.ExtraParams
			if extra == nil {
				extra = []string{}
			}
			rp.Device, rp.Peer, rp.OurWGPubkey, rp.ExtraParams = &p.WG.Device, &p.WG.Peer, p.WG.OurWGPubkey, &extra
		}
		peers = append(peers, rp)
	}
	r.Peers = &peers
	return r
}

// ---- Load / Store ---------------------------------------------------------

// Parse decodes a configuration from TOML. Unknown keys are an error. No
// validation of the referenced files is done.
func Parse(data []byte) (*Rosenpass, error) {
	var raw rawConfig
	dec := toml.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		var de *toml.DecodeError
		if errors.As(err, &de) {
			return nil, errors.New(de.String())
		}
		return nil, err
	}
	return raw.toConfig()
}

// Load reads a configuration file and resolves a leading `~` in paths.
// No validation is done, e.g. the paths are not checked for existence.
func Load(path string) (*Rosenpass, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c, err := Parse(data)
	if err != nil {
		return nil, err
	}

	resolve := func(p *string) error {
		r, err := ResolveTilde(*p)
		if err != nil {
			return err
		}
		*p = r
		return nil
	}
	resolveOpt := func(p *string) error {
		if p == nil {
			return nil
		}
		return resolve(p)
	}
	if c.Keypair != nil {
		if err := resolve(&c.Keypair.PublicKey); err != nil {
			return nil, err
		}
		if err := resolve(&c.Keypair.SecretKey); err != nil {
			return nil, err
		}
	}
	for i := range c.Peers {
		p := &c.Peers[i]
		if err := resolve(&p.PublicKey); err != nil {
			return nil, err
		}
		if err := resolveOpt(p.PreSharedKey); err != nil {
			return nil, err
		}
		if err := resolveOpt(p.KeyOut); err != nil {
			return nil, err
		}
	}
	c.ConfigFilePath = path
	return c, nil
}

// Marshal encodes the configuration as TOML.
func (c *Rosenpass) Marshal() ([]byte, error) { return toml.Marshal(c.toRaw()) }

// Store writes the configuration to path.
func (c *Rosenpass) Store(path string) error {
	data, err := c.Marshal()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Commit writes the configuration back to where it came from.
func (c *Rosenpass) Commit() error { return c.Store(c.ConfigFilePath) }

// ResolveTilde resolves a leading `~` path segment to the home directory.
// Only a path that is not absolute and whose first segment is exactly `~` is
// resolved: `~/foo` is, `~foo/bar`, `.~/foo` and `/~/foo` are not.
func ResolveTilde(p string) (string, error) {
	if p == "" || filepath.IsAbs(p) {
		return p, nil
	}
	isSep := func(r byte) bool { return r == '/' || (filepath.Separator == '\\' && r == '\\') }
	end := 0
	for end < len(p) && !isSep(p[end]) {
		end++
	}
	if p[:end] != "~" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", errors.New(`config file contains "~" but can not determine home directory`)
	}
	segs := strings.FieldsFunc(p[end:], func(r rune) bool { return r < 128 && isSep(byte(r)) })
	return strings.Join(append([]string{strings.TrimRight(home, "/")}, segs...), "/"), nil
}

// ---- Validation -----------------------------------------------------------

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

// Validate checks that the configuration is sound; e.g. that the referenced
// key files exist and hold valid keys.
func (c *Rosenpass) Validate() error {
	if kp := c.Keypair; kp != nil {
		if !isFile(kp.PublicKey) {
			return fmt.Errorf("could not find public-key file %q: no such file. Consider running `rosenpass gen-keys` to generate a new keypair.", kp.PublicKey)
		}
		if _, err := keyfile.LoadPublicKey(kp.PublicKey); err != nil {
			return fmt.Errorf("could not load public-key file %q: invalid key", kp.PublicKey)
		}
		if !isFile(kp.SecretKey) {
			return fmt.Errorf("could not find secret-key file %q: no such file. Consider running `rosenpass gen-keys` to generate a new keypair.", kp.SecretKey)
		}
		if _, err := keyfile.LoadSecretKey(kp.SecretKey); err != nil {
			return fmt.Errorf("could not load secret-key file %q: invalid key", kp.SecretKey)
		}
	}

	for i, p := range c.Peers {
		if !isFile(p.PublicKey) {
			return fmt.Errorf("peer %d public-key file %q does not exist", i, p.PublicKey)
		}
		if _, err := keyfile.LoadPublicKey(p.PublicKey); err != nil {
			return fmt.Errorf("peer %d public-key file %q is invalid", i, p.PublicKey)
		}

		if p.Endpoint != nil {
			if _, err := ResolveEndpoint(*p.Endpoint); err != nil {
				return fmt.Errorf("peer %d endpoint %s can not be parsed to a socket address", i, *p.Endpoint)
			}
		}

		if p.KeyOut == nil && (p.WG == nil || p.WG.Device == "" || p.WG.Peer == "") {
			return fmt.Errorf("peer %d has neither `key_out` nor valid wireguard config defined", i)
		}

		if wg := p.WG; wg != nil {
			if p.ProtocolVersion == V03 && wg.OurWGPubkey == nil {
				return fmt.Errorf("peer %d uses protocol version V03 and has a wireguard config, but no `our_wg_pubkey` is set", i)
			}
			if wg.OurWGPubkey != nil {
				if _, err := DecodeWGPubkeyB64(*wg.OurWGPubkey); err != nil {
					return fmt.Errorf("peer %d has an invalid `our_wg_pubkey` (expected a base64-encoded 32-byte key)", i)
				}
			}
		}

		if _, _, _, err := p.OskOrgAndLabel(); err != nil {
			return fmt.Errorf("Invalid OSK domain separation configuration for peer %d: %w", i, err)
		}
	}
	return nil
}

// CheckUsefulness checks that the configuration can be run.
//
// A keypair is needed unless the API is configured: then the keypair can be
// supplied through the API, and the server idles until that happened.
func (c *Rosenpass) CheckUsefulness() error {
	if c.Keypair == nil && !c.API.HasSources() {
		return errors.New("Specify a server keypair or some API connections to configure the keypair with. " +
			"Without a keypair, rosenpass can not operate.")
	}
	return nil
}

// OskOrgAndLabel returns the custom OSK domain separator of the peer, if any.
func (p *Peer) OskOrgAndLabel() (org string, label []string, ok bool, err error) {
	switch {
	case p.OskOrganization == nil && p.OskLabel == nil:
		return "", nil, false, nil
	case p.OskOrganization != nil && p.OskLabel != nil:
		return *p.OskOrganization, *p.OskLabel, true, nil
	case p.OskOrganization != nil:
		return "", nil, false, errors.New("Specified osk_organization but not osk_label in config file. You need to specify both, or none.")
	default:
		return "", nil, false, errors.New("Specified osk_label but not osk_organization in config file. You need to specify both, or none.")
	}
}

// DecodeWGPubkeyB64 decodes a base64 WireGuard public key (32 bytes).
func DecodeWGPubkeyB64(s string) ([32]byte, error) {
	var out [32]byte
	raw, err := base64.StdEncoding.Strict().DecodeString(s)
	if err != nil {
		return out, fmt.Errorf("can not decode base64-encoded WireGuard public key: %w", err)
	}
	if len(raw) != len(out) {
		return out, fmt.Errorf("invalid WireGuard public key length: expected %d bytes, got %d bytes", len(out), len(raw))
	}
	copy(out[:], raw)
	return out, nil
}

// ResolveEndpoint resolves "host:port" to all of its UDP addresses.
func ResolveEndpoint(s string) ([]netip.AddrPort, error) {
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return []netip.AddrPort{ap}, nil
	}
	host, portStr, err := net.SplitHostPort(s)
	if err != nil {
		return nil, err
	}
	port, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil {
		return nil, fmt.Errorf("invalid port %q", portStr)
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, err
	}
	var out []netip.AddrPort
	for _, ip := range ips {
		a, ok := netip.AddrFromSlice(ip)
		if !ok {
			continue
		}
		out = append(out, netip.AddrPortFrom(a.Unmap(), uint16(port)))
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no addresses found for %q", host)
	}
	return out, nil
}

// AddIfAny adds the IPv4 and IPv6 wildcard addresses to the listen list.
func (c *Rosenpass) AddIfAny(port uint16) {
	c.Listen = append(c.Listen,
		netip.AddrPortFrom(netip.IPv4Unspecified(), port),
		netip.AddrPortFrom(netip.IPv6Unspecified(), port))
}

// ExampleConfig is generated by `rosenpass gen-config`.
const ExampleConfig = `public_key = "/path/to/rp-public-key"
secret_key = "/path/to/rp-secret-key"
listen = [] # socket address to listen on (e.g. "[::]:10002")
verbosity = "Verbose" # options: "Quiet", "Verbose"

[[peers]]
# Commented out fields are optional
public_key = "/path/to/rp-peer-public-key"
endpoint = "127.0.0.1:9998"
# pre_shared_key = "/path/to/preshared-key"

# Choose to store the key in a file via ` + "`key_out`" + ` or pass it to WireGuard.
# You can also choose to do both.

# ========== outfile option ==========
# You can save the key from the handshake to a file.
key_out = "/path/to/rp-key-out.txt" # path to store the key

# ========== options for the WireGuard extension ==========
# Using the WireGuard extension is optional.
# See the whitepaper section 3.2 for more information.
# https://rosenpass.eu/docs/whitepaper

# device = "wg0" # WireGuard interface
# peer = "RULdRAtUw7SFfVfGD..." # WireGuard public key
# our_wg_pubkey = "LDn3YQZ3+4V..." # our WireGuard public key, required since protocol version 3
# extra_params = [] # passed to WireGuard ` + "`wg set`" + `
`
