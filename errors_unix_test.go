//go:build unix || js || wasip1

package core_test

import (
	"syscall"
	"testing"

	"darvaza.org/core"
)

// connectionReset is the code of a connection reset on this platform.
const connectionReset = syscall.ECONNRESET

// connectionAborted is the code of a connection aborted on this platform.
const connectionAborted = syscall.ECONNABORTED

func unixShortageAnswersTestCases() []stdErrorAnswersTestCase {
	return core.S(
		newTemporaryNotTimeoutCase("ENOBUFS", syscall.ENOBUFS),
		newTemporaryNotTimeoutCase("ENOBUFS from accept",
			newSyscallOpError("accept", syscall.ENOBUFS)),
		newTemporaryNotTimeoutCase("ENOBUFS from write",
			newSyscallOpError("write", syscall.ENOBUFS)),
		newTemporaryNotTimeoutCase("ENOMEM", syscall.ENOMEM),
		newTemporaryNotTimeoutCase("ENOMEM from accept",
			newSyscallOpError("accept", syscall.ENOMEM)),
		newTemporaryNotTimeoutCase("ENOMEM from open",
			newPathError("open", syscall.ENOMEM)),

		newNotTemporaryNotTimeoutCase("ENOMEM in PermanentError",
			core.NewPermanentError(syscall.ENOMEM)),
	)
}

// TestUnixShortageAnswers tests the IsTemporary and IsTimeout functions
// with the codes system calls give for a shortage of memory.
func TestUnixShortageAnswers(t *testing.T) {
	core.RunTestCases(t, unixShortageAnswersTestCases())
}
