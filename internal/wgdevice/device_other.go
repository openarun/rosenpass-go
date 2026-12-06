//go:build !linux && !freebsd

package wgdevice

import "runtime"

// Supported reports whether Create can work on this operating system.
const Supported = false

// Create always fails on this operating system.
func Create(name string) (Device, error) { return nil, &UnsupportedError{OS: runtime.GOOS} }
