#!/usr/bin/env bash
# Copy the Rust crypto_server_test_vector_1 vector into testdata/ and
# decompress the zstd-offloaded values (needs the `zstd` CLI).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SRC="${1:-$ROOT/../rosenpass-rs/rosenpass/.test_vectors}"
DST="$ROOT/testdata/crypto_server_test_vector_1"

command -v zstd >/dev/null 2>&1 || { echo "zstd not found" >&2; exit 1; }
mkdir -p "$DST"
rm -f "$DST"/crypto_server_test_vector_1.toml*
cp "$SRC/crypto_server_test_vector_1.toml" "$DST/"
for f in "$SRC"/crypto_server_test_vector_1.toml_offloaded_value_*.zstd; do
  b="$(basename "$f" .zstd)"
  zstd -d -q -f "$f" -o "$DST/$b.json"
done
echo "synced $(ls "$DST" | wc -l | tr -d ' ') files into $DST"
