.PHONY: test test-vectors interop build build-rp build-brokers clean generate-mceliece

CGO_ENABLED ?= 0
GOFLAGS ?=

test:
	CGO_ENABLED=$(CGO_ENABLED) go test $(GOFLAGS) ./...

test-vectors:
	CGO_ENABLED=$(CGO_ENABLED) go test $(GOFLAGS) ./internal/protocol -run TestVector -v

interop:
	scripts/interop-rust-go.sh

build:
	CGO_ENABLED=$(CGO_ENABLED) go build $(GOFLAGS) -o rosenpass ./cmd/rosenpass

build-rp:
	CGO_ENABLED=$(CGO_ENABLED) go build $(GOFLAGS) -trimpath -ldflags="-s -w" -o rp ./cmd/rp

build-brokers:
	CGO_ENABLED=$(CGO_ENABLED) go build $(GOFLAGS) -o rosenpass-wireguard-broker-socket-handler ./cmd/rosenpass-wireguard-broker-socket-handler
	CGO_ENABLED=$(CGO_ENABLED) go build $(GOFLAGS) -o rosenpass-wireguard-broker-privileged ./cmd/rosenpass-wireguard-broker-privileged

generate-mceliece:
	cd internal/kem/mceliece460896r3 && go generate .

clean:
	rm -f rosenpass rp rosenpass-linux-amd64 \
		rosenpass-wireguard-broker-socket-handler \
		rosenpass-wireguard-broker-privileged
