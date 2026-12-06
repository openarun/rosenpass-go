package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	toml "github.com/pelletier/go-toml/v2"

	"rosenpass-go/internal/appserver"
	"rosenpass-go/internal/broker"
	"rosenpass-go/internal/config"
	"rosenpass-go/internal/keyfile"
	"rosenpass-go/internal/protocol"
	"rosenpass-go/internal/wgdevice"
)

const defaultDevice = "rosenpass0"

// ---- TOML representation of the exchange-config file ----------------------

type rawExchangePeer struct {
	PublicKeysDir       *string `toml:"public_keys_dir"`
	Endpoint            *string `toml:"endpoint"`
	PersistentKeepalive *uint32 `toml:"persistent_keepalive"`
	AllowedIPs          *string `toml:"allowed_ips"`
	ProtocolVersion     *string `toml:"protocol_version"`
}

type rawExchangeOptions struct {
	Verbose        *bool             `toml:"verbose"`
	PrivateKeysDir *string           `toml:"private_keys_dir"`
	Dev            *string           `toml:"dev"`
	IP             *string           `toml:"ip"`
	Listen         *string           `toml:"listen"`
	Peers          []rawExchangePeer `toml:"peers"`
}

// parseExchangeConfig parses the TOML file of `rp exchange-config`:
//
//	verbose = false
//	private_keys_dir = "/path/to/private"
//	dev = "rosenpass0"          # optional
//	ip = "10.0.0.1/24"          # optional
//	listen = "0.0.0.0:9999"     # optional
//
//	[[peers]]
//	public_keys_dir = "/path/to/peer-public"
//	endpoint = "192.0.2.1:9999"      # optional
//	persistent_keepalive = 25        # optional
//	allowed_ips = "10.0.0.2/32"      # optional
//	protocol_version = "V03"         # optional, "V02" by default
//
// Unknown keys are rejected. Unlike rosenpass-rs, verbose and peers may be
// left out.
func parseExchangeConfig(data []byte) (*exchangeOptions, error) {
	var raw rawExchangeOptions
	dec := toml.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return nil, err
	}

	if raw.PrivateKeysDir == nil {
		return nil, errors.New("missing field `private_keys_dir`")
	}
	o := &exchangeOptions{
		PrivateKeysDir: *raw.PrivateKeysDir,
		Dev:            raw.Dev,
		IP:             raw.IP,
	}
	if raw.Verbose != nil {
		o.Verbose = *raw.Verbose
	}
	if raw.Listen != nil {
		addr, err := netip.ParseAddrPort(*raw.Listen)
		if err != nil {
			return nil, fmt.Errorf("invalid `listen` address %q: %w", *raw.Listen, err)
		}
		o.Listen = &addr
	}
	for i, rp := range raw.Peers {
		if rp.PublicKeysDir == nil {
			return nil, fmt.Errorf("peers[%d]: missing field `public_keys_dir`", i)
		}
		p := exchangePeer{
			PublicKeysDir:       *rp.PublicKeysDir,
			PersistentKeepalive: rp.PersistentKeepalive,
			AllowedIPs:          rp.AllowedIPs,
			ProtocolVersion:     config.V02,
		}
		if rp.Endpoint != nil {
			addr, err := netip.ParseAddrPort(*rp.Endpoint)
			if err != nil {
				return nil, fmt.Errorf("peers[%d]: invalid `endpoint` %q: %w", i, *rp.Endpoint, err)
			}
			p.Endpoint = &addr
		}
		if rp.ProtocolVersion != nil {
			switch v := config.ProtocolVersion(*rp.ProtocolVersion); v {
			case config.V02, config.V03:
				p.ProtocolVersion = v
			default:
				return nil, fmt.Errorf("peers[%d]: unknown variant `%s`, expected `V02` or `V03` for `protocol_version`", i, *rp.ProtocolVersion)
			}
		}
		o.Peers = append(o.Peers, p)
	}
	return o, nil
}

// ---- exchange ----------------------------------------------------------------

// exchangeDeps are the system services `exchange` relies on; tests replace
// them.
type exchangeDeps struct {
	// createDevice creates the WireGuard device.
	createDevice func(name string) (wgdevice.Device, error)
	// broker hands exchanged keys to WireGuard.
	broker broker.Broker
}

func systemDeps() exchangeDeps {
	return exchangeDeps{createDevice: wgdevice.Create, broker: broker.NewNative()}
}

// portPlusOne returns port + 1. WireGuard uses the port after the Rosenpass
// one.
func portPlusOne(port uint16) (uint16, error) {
	if port == 65535 {
		return 0, errors.New("port 65535 leaves no port for WireGuard (rosenpass port + 1)")
	}
	return port + 1, nil
}

// exchange creates a WireGuard device, configures it and runs Rosenpass key
// exchanges with the configured peers until ctx is done. The device is
// removed on return.
func exchange(ctx context.Context, opts *exchangeOptions, deps exchangeDeps) error {
	// Load our keys.
	wgsk, err := keyfile.LoadSymKeyB64(filepath.Join(opts.PrivateKeysDir, "wgsk"))
	if err != nil {
		return err
	}
	defer clear(wgsk[:])
	pqsk, err := keyfile.LoadSecretKey(filepath.Join(opts.PrivateKeysDir, "pqsk"))
	if err != nil {
		return err
	}
	defer clear(pqsk)
	pqpk, err := keyfile.LoadPublicKey(filepath.Join(opts.PrivateKeysDir, "pqpk"))
	if err != nil {
		return err
	}

	// Validate before touching the system.
	var wgPort *uint16
	if opts.Listen != nil {
		p, err := portPlusOne(opts.Listen.Port())
		if err != nil {
			return err
		}
		wgPort = &p
	}

	// Set up the WireGuard device.
	devName := defaultDevice
	if opts.Dev != nil {
		devName = *opts.Dev
	}
	dev, err := deps.createDevice(devName)
	if err != nil {
		return err
	}
	defer dev.Close()

	// Assign the WireGuard secret key and port.
	if err := dev.SetPrivateKeyAndListenPort(wgsk, wgPort); err != nil {
		return err
	}

	// Our WireGuard public key is required since protocol version 3.
	ourWGPubkey, err := wgPublicKey(wgsk)
	if err != nil {
		return err
	}
	clear(wgsk[:])

	if opts.IP != nil {
		if err := dev.AddIPAddress(*opts.IP); err != nil {
			return err
		}
	}

	var listen []netip.AddrPort
	if opts.Listen != nil {
		listen = append(listen, *opts.Listen)
	}
	srv, err := appserver.New(appserver.Options{
		SecretKey: pqsk,
		PublicKey: pqpk,
		Listen:    listen,
		Verbose:   opts.Verbose,
	})
	if err != nil {
		return err
	}
	clear(pqsk) // NewCryptoServer copied; drop the load buffer early
	defer srv.Close()

	for i := range opts.Peers {
		if err := addExchangePeer(srv, dev, deps.broker, &opts.Peers[i], ourWGPubkey); err != nil {
			return err
		}
	}

	slog.Info("Starting to perform rosenpass key exchanges!")
	err = srv.Run(ctx)
	if w, ok := deps.broker.(interface{ Wait() }); ok {
		w.Wait()
	}
	return err
}

func addExchangePeer(srv *appserver.Server, dev wgdevice.Device, b broker.Broker, peer *exchangePeer, ourWGPubkey [32]byte) error {
	wgpkText, err := os.ReadFile(filepath.Join(peer.PublicKeysDir, "wgpk"))
	if err != nil {
		return err
	}
	wgpkB64 := strings.TrimSpace(string(wgpkText))
	peerWGPubkey, err := config.DecodeWGPubkeyB64(wgpkB64)
	if err != nil {
		return fmt.Errorf("peer %q: %w", peer.PublicKeysDir, err)
	}
	pqpk, err := keyfile.LoadPublicKey(filepath.Join(peer.PublicKeysDir, "pqpk"))
	if err != nil {
		return err
	}
	var psk *[keyfile.SymKeyLen]byte
	if pskPath := filepath.Join(peer.PublicKeysDir, "psk"); exists(pskPath) {
		if psk, err = keyfile.LoadSymKeyB64(pskPath); err != nil {
			return err
		}
	}

	// Parameters for `wg set`; the peer's WireGuard endpoint uses port + 1.
	var extra []string
	if peer.Endpoint != nil {
		p, err := portPlusOne(peer.Endpoint.Port())
		if err != nil {
			return fmt.Errorf("peer %q: %w", peer.PublicKeysDir, err)
		}
		extra = append(extra, "endpoint", netip.AddrPortFrom(peer.Endpoint.Addr(), p).String())
	}
	if peer.PersistentKeepalive != nil {
		extra = append(extra, "persistent-keepalive", strconv.FormatUint(uint64(*peer.PersistentKeepalive), 10))
	}
	if peer.AllowedIPs != nil {
		extra = append(extra, "allowed-ips", *peer.AllowedIPs)
	}

	pc := appserver.PeerConfig{
		PSK:       psk,
		PublicKey: pqpk,
		Broker: &appserver.BrokerPeer{
			Broker: b,
			Config: broker.PeerConfig{Interface: dev.Name(), PeerID: peerWGPubkey, ExtraParams: extra},
		},
		Version: protocol.V02,
		OSK:     protocol.WireGuardPSKSeparator(),
	}
	if peer.Endpoint != nil {
		pc.Endpoint = peer.Endpoint.String()
	}
	if peer.ProtocolVersion == config.V03 {
		// Bind to the WireGuard public keys, required since protocol version 3.
		pc.Version = protocol.V03
		pc.WGBinding = &protocol.WireGuardKeyBinding{OurWGPubKey: ourWGPubkey, PeerWGPubKey: peerWGPubkey}
	}
	if _, err := srv.AddPeer(pc); err != nil {
		return fmt.Errorf("peer %q: %w", peer.PublicKeysDir, err)
	}

	// Configure routes, equivalent to `ip route replace <allowed_ips> dev <dev>`.
	if peer.AllowedIPs != nil {
		for _, ip := range strings.Split(*peer.AllowedIPs, ",") {
			if ip = strings.TrimSpace(ip); ip == "" {
				continue
			}
			if err := dev.ReplaceRoute(ip); err != nil {
				return fmt.Errorf("could not configure routes for peer %s: %w", wgpkB64, err)
			}
		}
	}
	return nil
}
