package protocol

import (
	"rosenpass-go/internal/hashdomain"
)

// wgExtLabels are the labels mixed into the additional data when a
// WireGuard key binding is present.
var wgExtLabels = [...][]byte{[]byte("rosenpass.eu"), []byte("wireguard psk")}

// WireGuardKeyBinding binds the derived keys to a pair of WireGuard public keys.
type WireGuardKeyBinding struct {
	OurWGPubKey  [KeyLen]byte
	PeerWGPubKey [KeyLen]byte
}

// PeerProtocolContext is the protocol context ("ctx" in the whitepaper) that
// is mixed into the chaining key at protocol steps IHI7/IHR7. It is derived
// separately for each role.
type PeerProtocolContext struct {
	AsInitiator [KeyLen]byte
	AsResponder [KeyLen]byte
}

// ContextFromPSK uses the PSK directly in both roles (V02 behaviour).
func ContextFromPSK(psk [KeyLen]byte) PeerProtocolContext {
	return PeerProtocolContext{AsInitiator: psk, AsResponder: psk}
}

// DeriveContext derives the protocol context for V03 from the PSK, the static
// public keys of both sides, and an optional WireGuard key binding.
func DeriveContext(psk [KeyLen]byte, spkm, spkt []byte, wg *WireGuardKeyBinding, v Version) (PeerProtocolContext, error) {
	var wgIni, wgRes *[KeyLen]byte
	var wgIniRev, wgResRev *[KeyLen]byte
	if wg != nil {
		wgIni, wgRes = &wg.OurWGPubKey, &wg.PeerWGPubKey
		wgIniRev, wgResRev = &wg.PeerWGPubKey, &wg.OurWGPubKey
	}
	asIni, err := deriveForOneRole(psk, spkm, spkt, wgIni, wgRes, wg != nil, v)
	if err != nil {
		return PeerProtocolContext{}, err
	}
	asRes, err := deriveForOneRole(psk, spkt, spkm, wgIniRev, wgResRev, wg != nil, v)
	if err != nil {
		return PeerProtocolContext{}, err
	}
	return PeerProtocolContext{AsInitiator: asIni, AsResponder: asRes}, nil
}

// deriveForOneRole mirrors PeerProtocolContext::derive_for_one_role.
// wgSPKI and wgSPKR are the WireGuard public keys of initiator and responder
// and are only used if hasWG is set.
func deriveForOneRole(psk [KeyLen]byte, spki, spkr []byte, wgSPKI, wgSPKR *[KeyLen]byte, hasWG bool, v Version) ([KeyLen]byte, error) {
	kind, ekem := v.KeyedHash(), v.EphemeralKEM()

	// User-defined additional data (uadc, uadi, uadr) is empty for now.

	// adc
	adc, err := hashdomain.AdditionalDataUserCommon(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	if hasWG {
		if adc, err = adc.MixMany(wgExtLabels[0], wgExtLabels[1]); err != nil {
			return [KeyLen]byte{}, err
		}
	}

	// adi
	adi, err := hashdomain.AdditionalDataUserInitiator(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	if hasWG {
		if adi, err = adi.MixMany(wgExtLabels[0], wgExtLabels[1], wgSPKI[:]); err != nil {
			return [KeyLen]byte{}, err
		}
	}

	// adr
	adr, err := hashdomain.AdditionalDataUserResponder(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	if hasWG {
		if adr, err = adr.MixMany(wgExtLabels[0], wgExtLabels[1], wgSPKR[:]); err != nil {
			return [KeyLen]byte{}, err
		}
	}

	adcV, adiV, adrV := adc.IntoValue(), adi.IntoValue(), adr.IntoValue()

	// ctxc
	ctxc, err := hashdomain.ProtocolContextCommon(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	if ctxc, err = ctxc.MixMany(psk[:], adcV[:]); err != nil {
		return [KeyLen]byte{}, err
	}

	// ctxi
	ctxi, err := hashdomain.ProtocolContextInitiator(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	if ctxi, err = ctxi.MixMany(spki, adiV[:]); err != nil {
		return [KeyLen]byte{}, err
	}

	// ctxr
	ctxr, err := hashdomain.ProtocolContextResponder(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	if ctxr, err = ctxr.MixMany(spkr, adrV[:]); err != nil {
		return [KeyLen]byte{}, err
	}

	ctxcV, ctxiV, ctxrV := ctxc.IntoValue(), ctxi.IntoValue(), ctxr.IntoValue()

	out, err := hashdomain.ProtocolContextOutput(kind, ekem)
	if err != nil {
		return [KeyLen]byte{}, err
	}
	if out, err = out.MixMany(ctxcV[:], ctxiV[:], ctxrV[:]); err != nil {
		return [KeyLen]byte{}, err
	}
	res := out.IntoValue()

	for _, b := range [][]byte{adcV[:], adiV[:], adrV[:], ctxcV[:], ctxiV[:], ctxrV[:]} {
		clear(b)
	}
	return res, nil
}
