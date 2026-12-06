//go:build !linux

package broker

// NewPrivileged returns the broker used by rosenpass-wireguard-broker-privileged.
// Netlink exists on Linux only; elsewhere the `wg` tool is run and waited for.
func NewPrivileged() (Broker, error) {
	return &Native{Synchronous: true}, nil
}
