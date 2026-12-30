//go:build !windows

package security

import "syscall"

// Avoid blocking on a file swapped for a FIFO after the type check.
const nonblock = syscall.O_NONBLOCK
