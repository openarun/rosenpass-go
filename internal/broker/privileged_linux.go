//go:build linux

package broker

import (
	"errors"
	"fmt"
	"os"

	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// netlinkBroker sets pre-shared keys over the WireGuard generic netlink
// family, like rosenpass-rs' NetlinkWireGuardBroker. It needs CAP_NET_ADMIN.
type netlinkBroker struct {
	c *wgctrl.Client
}

// NewPrivileged returns the broker used by rosenpass-wireguard-broker-privileged:
// on Linux it talks netlink to the kernel's WireGuard device directly.
func NewPrivileged() (Broker, error) {
	c, err := wgctrl.New()
	if err != nil {
		return nil, fmt.Errorf("could not connect to WireGuard: %w", err)
	}
	return &netlinkBroker{c: c}, nil
}

func (b *netlinkBroker) SetPSK(cfg PeerConfig, psk *[KeyLen]byte) error {
	dev, err := b.c.Device(cfg.Interface)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNoSuchInterface
		}
		return err
	}

	// Ensure that the peer exists by querying the device configuration.
	peerKey := wgtypes.Key(cfg.PeerID)
	found := false
	for _, p := range dev.Peers {
		if p.PublicKey == peerKey {
			found = true
			break
		}
	}
	if !found {
		return ErrNoSuchPeer
	}

	key := wgtypes.Key(*psk)
	defer clear(key[:])
	return b.c.ConfigureDevice(cfg.Interface, wgtypes.Config{
		Peers: []wgtypes.PeerConfig{{
			PublicKey:    peerKey,
			UpdateOnly:   true,
			PresharedKey: &key,
		}},
	})
}
