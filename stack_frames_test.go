//go:build !tinygo

package core_test

import (
	"fmt"
	"runtime"
	"strconv"
	"testing"

	"darvaza.org/core"
)

// TestCase validations
var (
	_ core.TestCase = frameSplitNameTestCase{}
	_ core.TestCase = capturedFrameFormatTestCase{}
	_ core.TestCase = capturedLineTestCase{}
	_ core.TestCase = stackTraceMaxDepthTestCase{}
)

const (
	MaxTestDepth = 16
	MaxTestSpace = 6
)

func TestHere(t *testing.T) {
	core.AssertMustEqual(t, "TestHere", fmt.Sprintf("%n", core.Here()), "Here")
	for i := range core.MaxDepth {
		f := deepHere(i)
		core.AssertMustEqual(t, "hereHere", fmt.Sprintf("%n", f), "depth %v", i)
	}
}

// Test that Here allocates no more than the frame it returns, and
// resolves its one program counter without allocating anything else.
func TestHereAllocs(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() { core.Here() })
	core.AssertTrue(t, allocs <= 1, "at most one allocation, got %v", allocs)
}

func hereHere() *core.Frame {
	return core.Here()
}

func deepHere(depth int) *core.Frame {
	if depth > 0 {
		return deepHere(depth - 1)
	}
	return hereHere()
}

func TestStackFrame(t *testing.T) {
	core.AssertMustEqual(t, "TestStackFrame", fmt.Sprintf("%n", core.StackFrame(0)), "StackFrame(0)")

	for i := range MaxTestDepth {
		for j := range MaxTestSpace {
			f := deepStackFrame(i, j)
			core.AssertMustEqual(t, "hereStackFrame", fmt.Sprintf("%n", f),
				"depth %v space %v", i, j)
		}
	}
}

func deeperStackFrame(depth, skip int) *core.Frame {
	if depth > 0 {
		return deeperStackFrame(depth-1, skip)
	}
	return core.StackFrame(skip + 1)
}

func hereStackFrame(depth int) *core.Frame {
	return deeperStackFrame(depth, depth)
}

func deepStackFrame(depth, space int) *core.Frame {
	if depth > 0 {
		return deepStackFrame(depth-1, space)
	}
	return hereStackFrame(space)
}

func TestStackTrace(t *testing.T) {
	stack := core.StackTrace(0)
	core.AssertMustTrue(t, len(stack) >= 2, "StackTrace(0) depth %v", len(stack))
	core.AssertMustEqual(t, "TestStackTrace", fmt.Sprintf("%n", stack[0]), "StackTrace(0) bottom frame")

	for i := range MaxTestDepth {
		for j := range MaxTestSpace {
			testDeepStackTrace(t, i, j)
		}
	}
}

type stackTraceExpectation struct {
	bottomFunc    string // Function at position 0
	recurringFunc string // Function that appears multiple times
	topFunc       string // Function we expect to find somewhere in the stack
	expectedCount int    // Expected count of recurringFunc
}

func testDeepStackTrace(t *testing.T, depth, space int) {
	t.Helper()
	stack := deepStackTrace(depth, space)

	expectation := stackTraceExpectation{
		bottomFunc:    "deeperStackTrace",
		recurringFunc: "deepStackTrace",
		topFunc:       "TestStackTrace",
		expectedCount: depth + 1, // deepStackTrace calls itself 'depth' times
	}

	analysis := analyzeStackTrace(stack, expectation)

	core.AssertMustEqual(t, 0, analysis.bottomPos, "StackTrace(%v, %v) %s position",
		depth, space, expectation.bottomFunc)
	core.AssertMustNotEqual(t, -1, analysis.topPos, "StackTrace(%v, %v) %s position",
		depth, space, expectation.topFunc)
	core.AssertMustEqual(t, expectation.expectedCount, analysis.recurringCount,
		"StackTrace(%v, %v) %s count", depth, space, expectation.recurringFunc)
}

func deeperStackTrace(depth, skip int) core.Stack {
	if depth > 0 {
		return deeperStackTrace(depth-1, skip)
	}
	return core.StackTrace(skip)
}

func deepStackTrace(depth, space int) core.Stack {
	if depth > 0 {
		return deepStackTrace(depth-1, space)
	}
	return deeperStackTrace(space, space)
}

type stackAnalysis struct {
	bottomPos      int
	topPos         int
	recurringCount int
}

func analyzeStackTrace(stack core.Stack, expectation stackTraceExpectation) stackAnalysis {
	analysis := stackAnalysis{bottomPos: -1, topPos: -1}

	for i, frame := range stack {
		analyzeFrame(&analysis, frame, i, expectation)
	}

	return analysis
}

func analyzeFrame(analysis *stackAnalysis, frame core.Frame, position int, expectation stackTraceExpectation) {
	funcName := frame.FuncName()
	switch funcName {
	case expectation.bottomFunc:
		if analysis.bottomPos == -1 {
			analysis.bottomPos = position
		}
	case expectation.topFunc:
		if analysis.topPos == -1 {
			analysis.topPos = position
		}
	case expectation.recurringFunc:
		analysis.recurringCount++
	default:
	}
}

// Test case for Frame.SplitName method
type frameSplitNameTestCase struct {
	name             string
	frame            *core.Frame
	expectedPkgName  string
	expectedFuncName string
}

func (tc frameSplitNameTestCase) Name() string {
	return tc.name
}

func (tc frameSplitNameTestCase) Test(t *testing.T) {
	pkgName, funcName := tc.frame.SplitName()
	core.AssertEqual(t, tc.expectedPkgName, pkgName, "package name")
	core.AssertEqual(t, tc.expectedFuncName, funcName, "function name")
}

func newFrameSplitNameTestCase(name string, frame *core.Frame, expectedPkgName,
	expectedFuncName string) frameSplitNameTestCase {
	return frameSplitNameTestCase{
		name:             name,
		frame:            frame,
		expectedPkgName:  expectedPkgName,
		expectedFuncName: expectedFuncName,
	}
}

func frameSplitNameTestCases() []frameSplitNameTestCase {
	return []frameSplitNameTestCase{
		newFrameSplitNameTestCase("current function", core.Here(), "darvaza.org/core_test", "frameSplitNameTestCases"),
	}
}

func TestFrameSplitName(t *testing.T) {
	core.RunTestCases(t, frameSplitNameTestCases())
}

// capturedFrameFormatTestCase formats a frame captured from a real call,
// where frameFormatTestCases builds its frames from chosen fields.
type capturedFrameFormatTestCase struct {
	name     string
	frame    *core.Frame
	format   string
	expected string
}

func (tc capturedFrameFormatTestCase) Name() string {
	return tc.name
}

func (tc capturedFrameFormatTestCase) Test(t *testing.T) {
	result := fmt.Sprintf(tc.format, tc.frame)
	core.AssertEqual(t, tc.expected, result, "formatted output")
}

func newCapturedFrameFormatTestCase(name string, frame *core.Frame,
	format, expected string) capturedFrameFormatTestCase {
	return capturedFrameFormatTestCase{
		name:     name,
		frame:    frame,
		format:   format,
		expected: expected,
	}
}

// capturedFrame returns the frame StackFrame reports for the call site of
// capturedFrame's caller, alongside the file and line runtime.Caller
// reports for the same site. The two reach the runtime by different
// routes, so the caller can state one against the other.
func capturedFrame(t *testing.T) (*core.Frame, string, int) {
	t.Helper()

	frame := core.StackFrame(1)
	_, file, line, ok := runtime.Caller(1)
	core.AssertMustTrue(t, ok, "runtime.Caller")

	return frame, file, line
}

func capturedFrameFormatTestCases(frame *core.Frame, file string,
	line int) []capturedFrameFormatTestCase {
	const funcName = "TestCapturedFrameFormat"
	const fullName = "darvaza.org/core_test." + funcName
	const baseFile = "stack_frames_test.go"
	const pkgFile = "darvaza.org/core_test/" + baseFile

	lineText := strconv.Itoa(line)

	return core.S(
		newCapturedFrameFormatTestCase("file %s", frame, "%s", baseFile),
		newCapturedFrameFormatTestCase("line %d", frame, "%d", lineText),
		newCapturedFrameFormatTestCase("name %n", frame, "%n", funcName),
		newCapturedFrameFormatTestCase("file:line %v", frame, "%v",
			baseFile+":"+lineText),
		newCapturedFrameFormatTestCase("file %+s", frame, "%+s",
			fullName+"\n\t"+file),
		newCapturedFrameFormatTestCase("name %+n", frame, "%+n", fullName),
		newCapturedFrameFormatTestCase("file:line %+v", frame, "%+v",
			fullName+"\n\t"+file+":"+lineText),
		newCapturedFrameFormatTestCase("file %#s", frame, "%#s", pkgFile),
		newCapturedFrameFormatTestCase("file:line %#v", frame, "%#v",
			pkgFile+":"+lineText),
	)
}

// Test Frame.Format against a captured frame. The expectations are built
// from what runtime.Caller reports for the same call site, so the
// preconditions state that StackFrame agrees with it on file and line.
func TestCapturedFrameFormat(t *testing.T) {
	frame, file, line := capturedFrame(t)

	core.AssertMustNotNil(t, frame, "captured frame")
	core.AssertMustEqual(t, file, frame.File(), "captured file")
	core.AssertMustEqual(t, line, frame.Line(), "captured line")

	core.RunTestCases(t, capturedFrameFormatTestCases(frame, file, line))
}

// capturedLineTestCase states the function and line that one frame of a
// captured stack resolves to. Where callerOfInlined is set, the row
// states the frame of a caller whose callee, the frame below it, was
// inlined into it, and it skips in a build where that did not happen.
type capturedLineTestCase struct {
	name            string
	wantFunc        string
	stack           core.Stack
	index           int
	wantLine        int
	callerOfInlined bool
}

func newCapturedLineTestCase(name string, stack core.Stack, index int,
	wantFunc string, wantLine int) capturedLineTestCase {
	return capturedLineTestCase{
		stack:    stack,
		name:     name,
		wantFunc: wantFunc,
		index:    index,
		wantLine: wantLine,
	}
}

func newCapturedLineInlinedTestCase(name string, stack core.Stack, index int,
	wantFunc string, wantLine int) capturedLineTestCase {
	tc := newCapturedLineTestCase(name, stack, index, wantFunc, wantLine)
	tc.callerOfInlined = true
	return tc
}

func (tc capturedLineTestCase) Name() string {
	return tc.name
}

func (tc capturedLineTestCase) Test(t *testing.T) {
	core.AssertMustTrue(t, tc.index < len(tc.stack), "frame %v captured", tc.index)
	if tc.callerOfInlined {
		core.AssertMustTrue(t, tc.index > 0, "callee frame captured")
		callee := core.FrameEntryForTest(tc.stack[tc.index-1])
		if callee != core.FrameEntryForTest(tc.stack[tc.index]) {
			t.Skip("the callee is not inlined in this build")
		}
	}

	frame := tc.stack[tc.index]
	core.AssertEqual(t, tc.wantFunc, frame.FuncName(), "function")
	core.AssertEqual(t, tc.wantLine, frame.Line(), "line")
}

// stackFromLastCall captures its stack through a call that ends the
// function, so the address the call returns to falls past the line of
// the call. It reports, through above, the line just above the call.
//
//go:noinline
func stackFromLastCall(st *core.Stack, above *int) {
	_, _, *above, _ = runtime.Caller(0)
	captureStack(st)
}

// captureStack stores the stack above it in st.
//
//go:noinline
func captureStack(st *core.Stack) {
	*st = core.StackTrace(1)
}

// stackThroughInlined captures its stack through stackInlined, which is
// small enough to inline into it, and reports the line just above that
// call.
//
//go:noinline
func stackThroughInlined() (st core.Stack, above int) {
	_, _, above, _ = runtime.Caller(0)
	st = stackInlined()
	return st, above
}

func stackInlined() core.Stack {
	return core.StackTrace(0)
}

func capturedLineTestCases() []capturedLineTestCase {
	var lastCall core.Stack
	var lastCallAbove int
	stackFromLastCall(&lastCall, &lastCallAbove)

	inlined, inlinedAbove := stackThroughInlined()

	return core.S(
		newCapturedLineTestCase("call ending its function", lastCall, 0,
			"stackFromLastCall", lastCallAbove+1),
		newCapturedLineInlinedTestCase("caller of an inlined function", inlined, 1,
			"stackThroughInlined", inlinedAbove+1),
	)
}

// Test that a captured frame reports the line of its call, where the
// address the call returns to sits on a later line, and where the
// function it calls is inlined into it.
func TestCapturedLine(t *testing.T) {
	core.RunTestCases(t, capturedLineTestCases())
}

// StackTrace documents a capture limited to MaxDepth frames, counted after
// the skip. Recurse past it so the buffer, rather than the stack, decides
// the length.
type stackTraceMaxDepthTestCase struct {
	name string
	skip int
}

func newStackTraceMaxDepthTestCase(name string, skip int) stackTraceMaxDepthTestCase {
	return stackTraceMaxDepthTestCase{name: name, skip: skip}
}

func (tc stackTraceMaxDepthTestCase) Name() string { return tc.name }

func (tc stackTraceMaxDepthTestCase) Test(t *testing.T) {
	stack := deepestStackTrace(core.MaxDepth, tc.skip)
	core.AssertEqual(t, core.MaxDepth, len(stack), "stack length")
}

func TestStackTraceMaxDepth(t *testing.T) {
	core.RunTestCases(t, core.S(
		newStackTraceMaxDepthTestCase("no skip", 0),
		newStackTraceMaxDepthTestCase("skip one", 1),
	))
}

func deepestStackTrace(depth, skip int) core.Stack {
	if depth > 0 {
		return deepestStackTrace(depth-1, skip)
	}
	return core.StackTrace(skip)
}

// StackFrame reaches a caller MaxDepth levels up when the stack is deep
// enough: the skip is counted before the capture, not out of it.
func TestStackFrameMaxDepth(t *testing.T) {
	frame := deepestStackFrame(core.MaxDepth+1, core.MaxDepth)
	core.AssertMustNotNil(t, frame, "frame")
	core.AssertEqual(t, "deepestStackFrame", fmt.Sprintf("%n", frame), "frame name")
}

func deepestStackFrame(depth, skip int) *core.Frame {
	if depth > 0 {
		return deepestStackFrame(depth-1, skip)
	}
	return core.StackFrame(skip)
}
