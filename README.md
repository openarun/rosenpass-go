# rosenpass-go

Go rewrite of [Rosenpass](https://rosenpass.eu/) — drop-in CLI compatibility with `rosenpass-rs`.

**Pure Go** (`CGO_ENABLED=0`). Classic McEliece Round 3 is ccgo-transpiled PQClean (SK 13568 / PK 524160 / CT 188).

## Status

| Area | State |
|------|--------|
| Crypto (McEliece R3, Kyber, ML-KEM, keyed hash, AEAD) | Pure Go |
| Protocol handshake V02/V03, poll/rekey/retransmit | Done |
| InitConf known-response cache | Done |
| Cookie DoS (CookieReply + under-load) | Done (always on) |
| `rosenpass` CLI + TOML + `wg` broker | Done |
| `rp` frontend | Done (Linux/FreeBSD; refuse elsewhere) |
| `experiment_api` (unix API + PSK broker bins) | Done |
| Rust V03 test-vector replay | Full match (4 msgs + OSK) |
| Rust↔Go interop | `scripts/interop-rust-go.sh` (V02+V03 both directions) |

## Build

```bash
make test          # CGO_ENABLED=0 go test ./...
make build         # → ./rosenpass
make build-rp      # → ./rp
make build-brokers # → broker helper binaries
```

Cross-compile (no C toolchain):

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o rosenpass-linux-arm64 ./cmd/rosenpass
```

McEliece stubs: `darwin/{amd64,arm64}`, `linux/{amd64,arm64}`, `freebsd/amd64`. Regenerate with `make generate-mceliece` (needs `ccgo`).

## Demo

```bash
make build
./rosenpass gen-keys --public-key a.pk --secret-key a.sk
./rosenpass gen-keys --public-key b.pk --secret-key b.sk

# terminal 1 (responder)
./rosenpass exchange public-key b.pk secret-key b.sk listen 127.0.0.1:9999 \
    peer public-key a.pk outfile b.key

# terminal 2 (initiator)
./rosenpass exchange public-key a.pk secret-key a.sk listen 127.0.0.1:9998 \
    peer public-key b.pk endpoint 127.0.0.1:9999 outfile a.key

cmp a.key b.key
```

## Rust test vector

```bash
make test-vectors
# or:
CGO_ENABLED=0 go test ./internal/protocol -run TestVector -v
```

Replays `testdata/crypto_server_test_vector_1/` (from Rust `.test_vectors`). Asserts wire messages + OSK `QB5ic9RyIc6RITpX74fU4WHtqkGo9lAGKf6T+X1As2A=`. Message-4 cookie field in the Rust vector is stale buffer garbage; Go zeroes it — test documents both.

Refresh from upstream: `scripts/sync-test-vectors.sh`.

## Rust ↔ Go interop

```bash
make interop
# or:
scripts/interop-rust-go.sh
```

Builds Go (+ Rust if missing), runs loopback exchanges both directions for V02 and V03. Passes when both `key_out` files match.

## API / brokers (Unix)

```
--api-listen-path --api-listen-fd --api-stream-fd
--psk-broker-path --psk-broker-fd --psk-broker-spawn (-p)
```

TOML `[api]` with `listen_path`, `listen_fd`, `stream_fd`. Handlers: Ping, SupplyKeypair, AddListenSocket, AddPskBroker. Helper bins: `rosenpass-wireguard-broker-socket-handler`, `rosenpass-wireguard-broker-privileged`.

## Known gaps

- Windows McEliece: link stub only (`stub_windows.go`); no real `zz_windows_*` crypto yet
- Windows PSK: named pipe preferred; temp-file fallback remains if pipe setup fails
- Manpage / shell completions
- Interop script not wired into CI by default
- Go GC cannot match Rust `SecretBox` / mlock; residual secret copies always possible

## License

MIT. See [LICENSE](LICENSE).

McEliece `csrc/`: PQClean / liboqs Round 3 (oqs-sys 0.8.0). Generated Go + wrappers follow that provenance.
