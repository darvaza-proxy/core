//go:build (unix || js || wasip1) && (!linux || tinygo)

package core

import "syscall"

// isShortageCode reports whether err is a code a system call gives for a
// shortage of memory.
func isShortageCode(err error) bool {
	switch err {
	case syscall.ENOBUFS, syscall.ENOMEM:
		return true
	default:
		return false
	}
}

// isTemporaryAcceptCode reports whether err is a code accept gives for a
// connection lost before it was accepted, which leaves the listener
// working.
//
// TinyGo uses this list on Linux too, as some of its targets build as
// Linux without all of Linux's codes.
func isTemporaryAcceptCode(err error) bool {
	switch err {
	case syscall.ECONNRESET, syscall.ECONNABORTED:
		return true
	default:
		return false
	}
}
