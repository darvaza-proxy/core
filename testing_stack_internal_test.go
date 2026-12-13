package core

import (
	"fmt"
	"testing"
)

var _ TestCase = checkTopFrameTestCase{}

// checkTopFrameTestCase exercises checkTopFrame on a chosen stack, with
// frames captured or not. A row states whether the check passes, and
// the essence of what it reports.
type checkTopFrameTestCase struct {
	name     string
	want     string
	report   string
	stack    Stack
	captured bool
	wantOK   bool
}

// newCheckTopFrameTestCase declares a row the check passes.
func newCheckTopFrameTestCase(name string, stack Stack, want string,
	captured bool, report string) checkTopFrameTestCase {
	return checkTopFrameTestCase{
		name:     name,
		stack:    stack,
		want:     want,
		captured: captured,
		report:   MustNotZeroForTest(report),
		wantOK:   true,
	}
}

// newCheckTopFrameTestCaseFails declares a row the check fails.
func newCheckTopFrameTestCaseFails(name string, stack Stack, want string,
	captured bool, report string) checkTopFrameTestCase {
	return checkTopFrameTestCase{
		name:     name,
		stack:    stack,
		want:     want,
		captured: captured,
		report:   MustNotZeroForTest(report),
		wantOK:   false,
	}
}

func (tc checkTopFrameTestCase) Name() string {
	return tc.name
}

func (tc checkTopFrameTestCase) Test(t *testing.T) {
	v := NewPanicErrorWithStackForTest(ErrSentinelForTest, tc.stack)
	ok, format, value := checkTopFrame(v, tc.want, tc.captured)
	report := fmt.Sprintf(format, value)

	AssertEqual(t, tc.wantOK, ok, "passed")
	AssertContains(t, report, tc.report, "report")
}

func TestCheckTopFrame(t *testing.T) {
	callPanic := NewStackForTest(
		"darvaza.org/core.callPanic",
		"darvaza.org/core.TestCheckTopFrame",
	)

	RunTestCases(t, S(
		newCheckTopFrameTestCase("top frame, frames captured",
			callPanic, "callPanic", true, `top frame "callPanic"`),
		newCheckTopFrameTestCase("top frame, frames not captured",
			callPanic, "callPanic", false, `top frame "callPanic"`),
		newCheckTopFrameTestCase("empty stack, frames not captured",
			nil, "callPanic", false, "top frame not checked"),

		newCheckTopFrameTestCaseFails("other top frame, frames captured",
			callPanic, "otherFunc", true, `got "callPanic"`),
		newCheckTopFrameTestCaseFails("other top frame, frames not captured",
			callPanic, "otherFunc", false, `got "callPanic"`),
		newCheckTopFrameTestCaseFails("empty stack, frames captured",
			nil, "callPanic", true, "empty call stack"),
	))
}
