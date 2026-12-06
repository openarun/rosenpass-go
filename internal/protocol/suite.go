package protocol

import (
	"sync"

	"rosenpass-go/internal/hashdomain"
	"rosenpass-go/internal/kem/kyber512r3"
	"rosenpass-go/internal/kem/mceliece460896r3"
	"rosenpass-go/internal/kem/mlkem512"
	"rosenpass-go/internal/keyedhash"
)

// kemOps bundles the operations and sizes of a KEM used by the protocol.
type kemOps struct {
	pkLen, skLen, ctLen int
	keygen              func(pk, sk []byte) error
	encaps              func(ct, ss, pk []byte) error
	decaps              func(ss, ct, sk []byte) error
}

// staticKEM is Classic McEliece 460896 (Round 3), used for static keys.
var staticKEM = kemOps{
	pkLen:  mceliece460896r3.PublicKeySize,
	skLen:  mceliece460896r3.PrivateKeySize,
	ctLen:  mceliece460896r3.CiphertextSize,
	keygen: mceliece460896r3.GenerateKeyPair,
	encaps: mceliece460896r3.Encapsulate,
	decaps: mceliece460896r3.Decapsulate,
}

var (
	kyberKEM = kemOps{
		pkLen:  kyber512r3.PublicKeySize,
		skLen:  kyber512r3.PrivateKeySize,
		ctLen:  kyber512r3.CiphertextSize,
		keygen: kyber512r3.GenerateKeyPair,
		encaps: kyber512r3.Encapsulate,
		decaps: kyber512r3.Decapsulate,
	}
	mlkemKEM = kemOps{
		pkLen:  mlkem512.PublicKeySize,
		skLen:  mlkem512.PrivateKeySize,
		ctLen:  mlkem512.CiphertextSize,
		keygen: mlkem512.GenerateKeyPair,
		encaps: mlkem512.Encapsulate,
		decaps: mlkem512.Decapsulate,
	}
)

// ephemeralKEMFor returns the ephemeral KEM of a protocol version.
func ephemeralKEMFor(v Version) kemOps {
	if v == V03 {
		return mlkemKEM
	}
	return kyberKEM
}

// suite caches the version-specific domain-separation values that are
// constant for the lifetime of the process.
type suite struct {
	version Version
	kind    keyedhash.Kind
	ekem    hashdomain.EphemeralKEM
	kem     kemOps

	ckInit hashdomain.Domain

	mixSep, hsEnc, iniEnc, resEnc [KeyLen]byte

	mac       hashdomain.Namespace
	biscuitAD hashdomain.Namespace
	peerID    hashdomain.Namespace
}

var (
	suitesOnce sync.Once
	suites     [2]*suite
	suitesErr  error
)

func buildSuite(v Version) (*suite, error) {
	s := &suite{
		version: v,
		kind:    v.KeyedHash(),
		ekem:    v.EphemeralKEM(),
		kem:     ephemeralKEMFor(v),
	}
	var err error
	if s.ckInit, err = hashdomain.CKInit(s.kind, s.ekem); err != nil {
		return nil, err
	}
	if s.mixSep, err = hashdomain.MixSeparator(s.kind, s.ekem); err != nil {
		return nil, err
	}
	if s.hsEnc, err = hashdomain.HSEnc(s.kind, s.ekem); err != nil {
		return nil, err
	}
	if s.iniEnc, err = hashdomain.IniEnc(s.kind, s.ekem); err != nil {
		return nil, err
	}
	if s.resEnc, err = hashdomain.ResEnc(s.kind, s.ekem); err != nil {
		return nil, err
	}
	if s.mac, err = hashdomain.Mac(s.kind, s.ekem); err != nil {
		return nil, err
	}
	if s.biscuitAD, err = hashdomain.BiscuitAD(s.kind, s.ekem); err != nil {
		return nil, err
	}
	if s.peerID, err = hashdomain.PeerID(s.kind, s.ekem); err != nil {
		return nil, err
	}
	return s, nil
}

// suiteFor returns the cached suite for a protocol version.
func suiteFor(v Version) (*suite, error) {
	if !v.valid() {
		return nil, ErrUnknownVersion
	}
	suitesOnce.Do(func() {
		for _, ver := range []Version{V02, V03} {
			s, err := buildSuite(ver)
			if err != nil {
				suitesErr = err
				return
			}
			suites[ver] = s
		}
	})
	if suitesErr != nil {
		return nil, suitesErr
	}
	return suites[v], nil
}
