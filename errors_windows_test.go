package core_test

import (
	"os"
	"syscall"
	"testing"

	"darvaza.org/core"
)

// connectionReset is the code of a connection reset on this platform.
const connectionReset = syscall.WSAECONNRESET

// connectionAborted is the code of a connection aborted on this platform.
const connectionAborted = syscall.WSAECONNABORTED

// newAcceptSocketError wraps errno as the net package wraps a failure to
// create the socket for the connection it is about to accept.
func newAcceptSocketError(errno syscall.Errno) error {
	return newOpError("accept", os.NewSyscallError("socket", errno))
}

func windowsShortageAnswersTestCases() []stdErrorAnswersTestCase {
	const (
		errnoWSAEMFILE  syscall.Errno = 10024
		errnoWSAENOBUFS syscall.Errno = 10055
	)

	return core.S(
		newTemporaryNotTimeoutCase("WSAEMFILE", errnoWSAEMFILE),
		newTemporaryNotTimeoutCase("WSAEMFILE from accept's socket",
			newAcceptSocketError(errnoWSAEMFILE)),
		newTemporaryNotTimeoutCase("WSAENOBUFS", errnoWSAENOBUFS),
		newTemporaryNotTimeoutCase("WSAENOBUFS from accept's socket",
			newAcceptSocketError(errnoWSAENOBUFS)),
		newTemporaryNotTimeoutCase("WSAENOBUFS from write",
			newSyscallOpError("write", errnoWSAENOBUFS)),

		newNotTemporaryNotTimeoutCase("WSAEACCES from accept's socket",
			newAcceptSocketError(syscall.WSAEACCES)),
		newNotTemporaryNotTimeoutCase("WSAENOBUFS in PermanentError",
			core.NewPermanentError(errnoWSAENOBUFS)),
	)
}

// TestWindowsShortageAnswers tests the IsTemporary and IsTimeout
// functions with the codes Winsock gives for a shortage of sockets or
// buffers.
func TestWindowsShortageAnswers(t *testing.T) {
	core.RunTestCases(t, windowsShortageAnswersTestCases())
}

func windowsSystemShortageAnswersTestCases() []stdErrorAnswersTestCase {
	const (
		errnoTooManyOpenFiles  syscall.Errno = 4
		errnoNotEnoughMemory   syscall.Errno = 8
		errnoOutOfMemory       syscall.Errno = 14
		errnoNoSystemResources syscall.Errno = 1450
	)

	return core.S(
		newTemporaryNotTimeoutCase("ERROR_TOO_MANY_OPEN_FILES",
			errnoTooManyOpenFiles),
		newTemporaryNotTimeoutCase("ERROR_TOO_MANY_OPEN_FILES from open",
			newPathError("open", errnoTooManyOpenFiles)),
		newTemporaryNotTimeoutCase("ERROR_NOT_ENOUGH_MEMORY",
			errnoNotEnoughMemory),
		newTemporaryNotTimeoutCase("ERROR_NOT_ENOUGH_MEMORY from open",
			newPathError("open", errnoNotEnoughMemory)),
		newTemporaryNotTimeoutCase("ERROR_OUTOFMEMORY", errnoOutOfMemory),
		newTemporaryNotTimeoutCase("ERROR_OUTOFMEMORY from open",
			newPathError("open", errnoOutOfMemory)),
		newTemporaryNotTimeoutCase("ERROR_NO_SYSTEM_RESOURCES",
			errnoNoSystemResources),
		newTemporaryNotTimeoutCase("ERROR_NO_SYSTEM_RESOURCES from write",
			newPathError("write", errnoNoSystemResources)),

		newNotTemporaryNotTimeoutCase("ERROR_ACCESS_DENIED from open",
			newPathError("open", syscall.ERROR_ACCESS_DENIED)),
		newNotTemporaryNotTimeoutCase("ERROR_NOT_ENOUGH_MEMORY in PermanentError",
			core.NewPermanentError(errnoNotEnoughMemory)),
	)
}

// TestWindowsSystemShortageAnswers tests the IsTemporary and IsTimeout
// functions with the codes Windows gives for a shortage of memory, file
// handles or system resources.
func TestWindowsSystemShortageAnswers(t *testing.T) {
	core.RunTestCases(t, windowsSystemShortageAnswersTestCases())
}

func windowsMemoryLimitAnswersTestCases() []stdErrorAnswersTestCase {
	const (
		errnoNonPagedSystemResources syscall.Errno = 1451
		errnoPagedSystemResources    syscall.Errno = 1452
		errnoWorkingSetQuota         syscall.Errno = 1453
		errnoPageFileQuota           syscall.Errno = 1454
		errnoCommitmentLimit         syscall.Errno = 1455
		errnoNotEnoughQuota          syscall.Errno = 1816
	)

	return core.S(
		newTemporaryNotTimeoutCase("ERROR_NONPAGED_SYSTEM_RESOURCES",
			errnoNonPagedSystemResources),
		newTemporaryNotTimeoutCase("ERROR_PAGED_SYSTEM_RESOURCES",
			errnoPagedSystemResources),
		newTemporaryNotTimeoutCase("ERROR_WORKING_SET_QUOTA",
			errnoWorkingSetQuota),
		newTemporaryNotTimeoutCase("ERROR_PAGEFILE_QUOTA", errnoPageFileQuota),
		newTemporaryNotTimeoutCase("ERROR_COMMITMENT_LIMIT",
			errnoCommitmentLimit),
		newTemporaryNotTimeoutCase("ERROR_COMMITMENT_LIMIT from fork/exec",
			newPathError("fork/exec", errnoCommitmentLimit)),
		newTemporaryNotTimeoutCase("ERROR_NOT_ENOUGH_QUOTA",
			errnoNotEnoughQuota),
		newTemporaryNotTimeoutCase("ERROR_NOT_ENOUGH_QUOTA from write",
			newPathError("write", errnoNotEnoughQuota)),

		newNotTemporaryNotTimeoutCase("ERROR_COMMITMENT_LIMIT in PermanentError",
			core.NewPermanentError(errnoCommitmentLimit)),
	)
}

// TestWindowsMemoryLimitAnswers tests the IsTemporary and IsTimeout
// functions with the codes Windows gives when a memory pool, a quota or the
// limit on committed memory is used up.
func TestWindowsMemoryLimitAnswers(t *testing.T) {
	core.RunTestCases(t, windowsMemoryLimitAnswersTestCases())
}
