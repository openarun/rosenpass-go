//go:build windows

package mceliece460896r3

import "modernc.org/libc"

// Windows has no ccgo-generated PQClean stubs yet (csrc RNG uses /dev/urandom).
// These placeholders let dependents (keyfile, config) compile; crypto calls fail.

func PQCLEAN_MCELIECE460896_VEC_crypto_kem_keypair(tls *libc.TLS, pk, sk uintptr) int32 {
	return -1
}

func PQCLEAN_MCELIECE460896_VEC_crypto_kem_enc(tls *libc.TLS, c, key, pk uintptr) int32 {
	return -1
}

func PQCLEAN_MCELIECE460896_VEC_crypto_kem_dec(tls *libc.TLS, key, c, sk uintptr) int32 {
	return -1
}
