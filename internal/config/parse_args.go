package config

import (
	"errors"
	"fmt"
)

type argState int

const (
	stOwn argState = iota
	stOwnPublicKey
	stOwnSecretKey
	stOwnListen
	stPeer
	stPeerPsk
	stPeerPublicKey
	stPeerEndpoint
	stPeerOutfile
	stPeerWireguardDev
	stPeerWireguardPeer
	stPeerWireguardExtraArgs
)

// ParseArgs parses the token grammar of `rosenpass exchange`:
//
//	public-key <PATH> secret-key <PATH> [listen <ADDR>:<PORT>]... [verbose]
//	peer public-key <PATH> [endpoint <HOST/IP>:<PORT>] [preshared-key <PATH>]
//	     [outfile <PATH>] [wireguard <DEV> <PEER> [EXTRA_ARGS]...]
//
// The token `peer` always starts a new peer, even inside the extra arguments
// of the wireguard part. `private-key` is a deprecated alias of `secret-key`.
// The returned configuration is not validated.
func ParseArgs(args []string, warn func(string)) (*Rosenpass, error) {
	if warn == nil {
		warn = func(string) {}
	}
	c := New(&Keypair{})

	alreadySet := map[argState]bool{}
	// insert reports whether k was newly added.
	insert := func(k argState) bool {
		if alreadySet[k] {
			return false
		}
		alreadySet[k] = true
		return true
	}

	state := stOwn
	var cur *Peer
	commit := func() {
		if cur != nil {
			c.Peers = append(c.Peers, *cur)
		}
	}

	for _, arg := range args {
		switch {
		// ---- own configuration ----
		case state == stOwn && cur == nil:
			switch arg {
			case "public-key":
				state = stOwnPublicKey
			case "secret-key":
				state = stOwnSecretKey
			case "private-key":
				warn("the private-key argument is deprecated, please use secret-key instead")
				state = stOwnSecretKey
			case "listen":
				state = stOwnListen
			case "verbose":
				c.Verbosity = Verbose
			case "peer":
				if !alreadySet[stOwnPublicKey] {
					return nil, errors.New("public-key file must be set")
				}
				if !alreadySet[stOwnSecretKey] {
					return nil, errors.New("secret-key file must be set")
				}
				clear(alreadySet)
				cur = &Peer{ProtocolVersion: V02}
				state = stPeer
			default:
				return nil, fmt.Errorf("unrecognised argument %s", arg)
			}
		case state == stOwnPublicKey:
			if !insert(stOwnPublicKey) {
				return nil, errors.New("public-key was already set")
			}
			c.Keypair.PublicKey = arg
			state = stOwn
		case state == stOwnSecretKey:
			if !insert(stOwnSecretKey) {
				return nil, errors.New("secret-key was already set")
			}
			c.Keypair.SecretKey = arg
			state = stOwn
		case state == stOwnListen:
			alreadySet[stOwnListen] = true // multiple listen directives are allowed
			addrs, err := ResolveEndpoint(arg)
			if err != nil {
				return nil, fmt.Errorf("invalid listen address %q: %w", arg, err)
			}
			c.Listen = append(c.Listen, addrs...)
			state = stOwn

		// ---- peers ----
		case (state == stPeer || state == stPeerWireguardExtraArgs) && arg == "peer":
			commit()
			clear(alreadySet)
			cur = &Peer{ProtocolVersion: V02}
			state = stPeer
		case state == stPeer && arg == "public-key":
			state = stPeerPublicKey
		case state == stPeer && arg == "endpoint":
			state = stPeerEndpoint
		case state == stPeer && arg == "preshared-key":
			state = stPeerPsk
		case state == stPeer && arg == "outfile":
			state = stPeerOutfile
		case state == stPeer && arg == "wireguard":
			state = stPeerWireguardDev
		case state == stPeerPublicKey:
			if !insert(stPeerPublicKey) {
				return nil, errors.New("public-key was already set")
			}
			cur.PublicKey = arg
			state = stPeer
		case state == stPeerEndpoint:
			if !insert(stPeerEndpoint) {
				return nil, errors.New("endpoint was already set")
			}
			e := arg
			cur.Endpoint = &e
			state = stPeer
		case state == stPeerPsk:
			if !insert(stPeerPsk) {
				return nil, errors.New("peer psk was already set")
			}
			p := arg
			cur.PreSharedKey = &p
			state = stPeer
		case state == stPeerOutfile:
			if !insert(stPeerOutfile) {
				return nil, errors.New("peer outfile was already set")
			}
			o := arg
			cur.KeyOut = &o
			state = stPeer
		case state == stPeerWireguardDev:
			if !insert(stPeerWireguardDev) {
				return nil, errors.New("peer wireguard-dev was already set")
			}
			cur.WG = &WireGuard{Device: arg}
			state = stPeerWireguardPeer
		case state == stPeerWireguardPeer:
			if !insert(stPeerWireguardPeer) {
				return nil, errors.New("peer wireguard-peer was already set")
			}
			cur.WG.Peer = arg
			state = stPeerWireguardExtraArgs
		case state == stPeerWireguardExtraArgs:
			cur.WG.ExtraParams = append(cur.WG.ExtraParams, arg)

		default: // stPeer with an unknown token
			return nil, fmt.Errorf("unrecognised argument %s", arg)
		}
	}

	commit()
	return c, nil
}
