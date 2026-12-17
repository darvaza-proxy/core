package core_test

import (
	"testing"

	"darvaza.org/core"
)

var _ core.TestCase = assertTopFrameTestCase{}

// assertTopFrameTestCase exercises AssertTopFrame and its Must form on
// the same value. A row states whether the assertion passes, and the
// essence of the failure it reports where it does not.
type assertTopFrameTestCase struct {
	v        any
	name     string
	want     string
	failure  string
	wantPass bool
}

// newAssertTopFrameTestCase declares a row the assertion passes.
func newAssertTopFrameTestCase(name string, v any,
	want string) assertTopFrameTestCase {
	return assertTopFrameTestCase{
		v:        v,
		name:     name,
		want:     want,
		wantPass: true,
	}
}

// newAssertTopFrameTestCaseFails declares a row the assertion fails,
// with the essence of the failure it reports.
func newAssertTopFrameTestCaseFails(name string, v any, want,
	failure string) assertTopFrameTestCase {
	return assertTopFrameTestCase{
		v:        v,
		name:     name,
		want:     want,
		failure:  failure,
		wantPass: false,
	}
}

func (tc assertTopFrameTestCase) Name() string {
	return tc.name
}

func (tc assertTopFrameTestCase) Test(t *testing.T) {
	mock := &core.MockT{}
	ok := core.AssertTopFrame(mock, tc.v, tc.want, "top frame")

	mustMock := &core.MockT{}
	mustOK := mustMock.Run("must", func(mt core.T) {
		core.AssertMustTopFrame(mt, tc.v, tc.want, "top frame")
		mt.Log(core.MustContinuationLogForTest)
	})

	if !tc.wantPass {
		assertFailed(t, mock, ok, tc.failure, "AssertTopFrame")
		core.AssertMustAbortedForTest(t, mustMock, mustOK)
		return
	}

	assertPassed(t, mock, ok, "AssertTopFrame")
	core.AssertMustContinuedForTest(t, mustMock, mustOK)
}

// newGenericPanicPayload builds a *PanicError whose stack starts in this
// generic function.
func newGenericPanicPayload[T any]() *core.PanicError {
	return core.NewPanicError(0, core.ErrSentinelForTest)
}

var _ core.CallStacker = chosenStack(nil)

// chosenStack is a CallStacker carrying a stack the test chooses, in
// place of one captured from the runtime.
type chosenStack core.Stack

// CallStack returns the chosen stack.
func (cs chosenStack) CallStack() core.Stack {
	return core.Stack(cs)
}

// newChosenStack returns a chosenStack of frames named by names, top
// first.
func newChosenStack(names ...string) chosenStack {
	return chosenStack(core.NewStackForTest(names...))
}

// assertTopFrameTestCases lists the values AssertTopFrame passes, then
// the ones it fails. NewPanicPayloadForTest builds a *PanicError whose
// stack starts in NewPanicPayloadForTest itself; a zero PanicError
// carries no stack. A chosenStack carries the frames it is given, so
// its rows run the same whether or not frames are captured. The other
// rows that fail on the frames a stack carries, or lacks, need a
// runtime that reports them; without one, an empty stack passes.
func assertTopFrameTestCases() []assertTopFrameTestCase {
	callPanic := newChosenStack(
		"darvaza.org/core_test.callPanic",
		"darvaza.org/core_test.TestAssertTopFrame",
	)
	genericFunc := newChosenStack(
		"darvaza.org/core_test.newGenericPanicPayload[...]",
	)

	tcs := core.S(
		newAssertTopFrameTestCase("PanicError",
			core.NewPanicPayloadForTest(), "NewPanicPayloadForTest"),
		newAssertTopFrameTestCase("generic function",
			newGenericPanicPayload[int](), "newGenericPanicPayload"),
		newAssertTopFrameTestCase("Catch of a plain panic",
			core.Catch(core.PanicPlainForTest), "PanicPlainForTest"),
		newAssertTopFrameTestCase("chosen stack",
			callPanic, "callPanic"),
		newAssertTopFrameTestCase("chosen generic function",
			genericFunc, "newGenericPanicPayload"),

		newAssertTopFrameTestCaseFails("chosen stack, other top frame",
			callPanic, "otherFunc", `got "callPanic"`),
		newAssertTopFrameTestCaseFails("chosen stack, second frame",
			callPanic, "TestAssertTopFrame", `got "callPanic"`),
		newAssertTopFrameTestCaseFails("nil",
			nil, "NewPanicPayloadForTest", "got nil"),
		newAssertTopFrameTestCaseFails("nil PanicError",
			(*core.PanicError)(nil), "NewPanicPayloadForTest", "got nil"),
		newAssertTopFrameTestCaseFails("not a CallStacker",
			core.ErrSentinelForTest, "NewPanicPayloadForTest", "expected a CallStacker"),
	)

	if canCaptureStack {
		tcs = append(tcs,
			newAssertTopFrameTestCaseFails("other top frame",
				core.NewPanicPayloadForTest(), "callPanic",
				`got "NewPanicPayloadForTest"`),
			newAssertTopFrameTestCaseFails("empty stack",
				&core.PanicError{}, "NewPanicPayloadForTest", "empty call stack"),
		)
	} else {
		tcs = append(tcs,
			newAssertTopFrameTestCase("empty stack",
				&core.PanicError{}, "NewPanicPayloadForTest"),
		)
	}
	return tcs
}

func TestAssertTopFrame(t *testing.T) {
	core.RunTestCases(t, assertTopFrameTestCases())
}
