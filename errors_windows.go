package core

import "syscall"

// Winsock codes for a shortage, which the syscall package does not name.
const (
	errnoWSAEMFILE  syscall.Errno = 10024 // no more socket descriptors
	errnoWSAENOBUFS syscall.Errno = 10055 // no buffer space
)

// isShortageCode reports whether err is a code Winsock gives for a
// shortage of sockets or buffers.
func isShortageCode(err error) bool {
	switch err {
	case errnoWSAEMFILE, errnoWSAENOBUFS:
		return true
	default:
		return false
	}
}

// isTemporaryAcceptCode reports whether err is a code accept gives for a
// connection lost before it was accepted, which leaves the listener
// working.
func isTemporaryAcceptCode(err error) bool {
	switch err {
	case syscall.WSAECONNRESET, syscall.WSAECONNABORTED:
		return true
	default:
		return false
	}
}
