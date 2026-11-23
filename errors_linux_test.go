//go:build !tinygo

package core_test

import (
	"syscall"
	"testing"

	"darvaza.org/core"
)

func linuxAcceptAnswersTestCases() []stdErrorAnswersTestCase {
	return core.S(
		newTemporaryNotTimeoutCase("ENETDOWN",
			newSyscallOpError("accept", syscall.ENETDOWN)),
		newTemporaryNotTimeoutCase("EPROTO",
			newSyscallOpError("accept", syscall.EPROTO)),
		newTemporaryNotTimeoutCase("ENOPROTOOPT",
			newSyscallOpError("accept", syscall.ENOPROTOOPT)),
		newTemporaryNotTimeoutCase("EHOSTDOWN",
			newSyscallOpError("accept", syscall.EHOSTDOWN)),
		newTemporaryNotTimeoutCase("ENONET",
			newSyscallOpError("accept", syscall.ENONET)),
		newTemporaryNotTimeoutCase("EHOSTUNREACH",
			newSyscallOpError("accept", syscall.EHOSTUNREACH)),
		newTemporaryNotTimeoutCase("ENETUNREACH",
			newSyscallOpError("accept", syscall.ENETUNREACH)),

		newNotTemporaryNotTimeoutCase("EOPNOTSUPP",
			newSyscallOpError("accept", syscall.EOPNOTSUPP)),
		newNotTemporaryNotTimeoutCase("ENETDOWN from read",
			newSyscallOpError("read", syscall.ENETDOWN)),
	)
}

// TestLinuxAcceptAnswers tests the IsTemporary and IsTimeout functions
// with the pending network errors accept(2) lists.
func TestLinuxAcceptAnswers(t *testing.T) {
	core.RunTestCases(t, linuxAcceptAnswersTestCases())
}
