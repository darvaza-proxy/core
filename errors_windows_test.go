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
