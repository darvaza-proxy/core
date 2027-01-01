package core

import "syscall"

// System and Winsock codes for a shortage, which the syscall package does
// not name.
const (
	errnoTooManyOpenFiles        syscall.Errno = 4     // ERROR_TOO_MANY_OPEN_FILES
	errnoNotEnoughMemory         syscall.Errno = 8     // ERROR_NOT_ENOUGH_MEMORY
	errnoOutOfMemory             syscall.Errno = 14    // ERROR_OUTOFMEMORY
	errnoNoSystemResources       syscall.Errno = 1450  // ERROR_NO_SYSTEM_RESOURCES
	errnoNonPagedSystemResources syscall.Errno = 1451  // ERROR_NONPAGED_SYSTEM_RESOURCES
	errnoPagedSystemResources    syscall.Errno = 1452  // ERROR_PAGED_SYSTEM_RESOURCES
	errnoWorkingSetQuota         syscall.Errno = 1453  // ERROR_WORKING_SET_QUOTA
	errnoPageFileQuota           syscall.Errno = 1454  // ERROR_PAGEFILE_QUOTA
	errnoCommitmentLimit         syscall.Errno = 1455  // ERROR_COMMITMENT_LIMIT
	errnoNotEnoughQuota          syscall.Errno = 1816  // ERROR_NOT_ENOUGH_QUOTA
	errnoWSAEMFILE               syscall.Errno = 10024 // no more socket descriptors
	errnoWSAENOBUFS              syscall.Errno = 10055 // no buffer space
)

// isShortageCode reports whether err is a code Windows or Winsock gives for
// a shortage of memory, buffers, sockets, open files or system resources,
// or for a memory quota or limit used up.
func isShortageCode(err error) bool {
	switch err {
	case errnoTooManyOpenFiles, errnoNotEnoughMemory, errnoOutOfMemory,
		errnoNoSystemResources, errnoNonPagedSystemResources,
		errnoPagedSystemResources, errnoWorkingSetQuota, errnoPageFileQuota,
		errnoCommitmentLimit, errnoNotEnoughQuota,
		errnoWSAEMFILE, errnoWSAENOBUFS:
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
