package core

import "syscall"

// System and Winsock codes for a shortage, which the syscall package does
// not name.
const (
	errnoTooManyOpenFiles  syscall.Errno = 4     // ERROR_TOO_MANY_OPEN_FILES
	errnoNotEnoughMemory   syscall.Errno = 8     // ERROR_NOT_ENOUGH_MEMORY
	errnoOutOfMemory       syscall.Errno = 14    // ERROR_OUTOFMEMORY
	errnoNoSystemResources syscall.Errno = 1450  // ERROR_NO_SYSTEM_RESOURCES
	errnoWSAEMFILE         syscall.Errno = 10024 // no more socket descriptors
	errnoWSAENOBUFS        syscall.Errno = 10055 // no buffer space
)

// isShortageCode reports whether err is a code Windows or Winsock gives for
// a shortage of memory, buffers, sockets, open files or system resources.
func isShortageCode(err error) bool {
	switch err {
	case errnoTooManyOpenFiles, errnoNotEnoughMemory, errnoOutOfMemory,
		errnoNoSystemResources, errnoWSAEMFILE, errnoWSAENOBUFS:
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
