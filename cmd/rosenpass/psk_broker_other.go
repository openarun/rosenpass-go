//go:build !unix

package main

import (
	"errors"

	"rosenpass-go/internal/broker"
)

// connectPSKBroker returns the native broker; the broker socket protocol
// needs unix sockets, which are not supported here.
func connectPSKBroker(o *apiOptions) (broker.Broker, error) {
	if o.brokerSource() != brokerNative {
		return nil, errors.New("the --psk-broker-* options are only supported on unix systems")
	}
	return broker.NewNative(), nil
}
