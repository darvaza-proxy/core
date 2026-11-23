//go:build !tinygo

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

// isTemporaryAcceptCode reports whether err is a code accept gives while
// the listener still works: for a connection lost before it was accepted,
// or for a pending network error, which accept(2) says to retry.
// EOPNOTSUPP, though accept(2) lists it among the network errors, is left
// out: a Unix datagram socket, which net.FileListener takes, gives it on
// every accept.
func isTemporaryAcceptCode(err error) bool {
	switch err {
	case syscall.ECONNRESET, syscall.ECONNABORTED,
		syscall.ENETDOWN, syscall.EPROTO, syscall.ENOPROTOOPT,
		syscall.EHOSTDOWN, syscall.ENONET, syscall.EHOSTUNREACH,
		syscall.ENETUNREACH:
		return true
	default:
		return false
	}
}
