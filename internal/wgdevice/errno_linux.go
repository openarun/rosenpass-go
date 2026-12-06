//go:build linux

package wgdevice

import "syscall"

// errNoDevice is the "no such device" error reported when a link vanished.
var errNoDevice error = syscall.ENODEV
