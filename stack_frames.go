//go:build !tinygo

package core

import "runtime"

// canCaptureStack tells whether the runtime reports call frames, so
// the stacks captured here carry them.
const canCaptureStack = true

// frameForPC resolves pc, as runtime.Callers returns it. That is the
// address after the call, which can sit on a later line than the call,
// or, for the caller of an inlined function, in the inlined body, so the
// function, file and line all come from pc - 1, on the call itself.
func frameForPC(pc uintptr) Frame {
	var entry uintptr
	var name string
	var file string
	var line int

	if fp := runtime.FuncForPC(pc - 1); fp != nil {
		entry = fp.Entry()
		name = fp.Name()
		file, line = fp.FileLine(pc - 1)
	} else {
		name = "unknown"
		file = "unknown"
	}

	return Frame{
		pc:    pc,
		entry: entry,
		name:  name,
		file:  file,
		line:  line,
	}
}

// Here captures and returns the current stack frame where it was called.
// This is useful for capturing the immediate calling context for debugging.
//
// A called function always has a caller, so the capture cannot come up
// empty and Here always returns a frame.
//
// Example:
//
//	frame := Here()
//	fmt.Printf("Called from %s at %s", frame.FuncName(), frame.FileLine())
func Here() *Frame {
	var pcs [1]uintptr

	callers := MustOK(getCallers(0, pcs[:]))

	f := frameForPC(callers[0])
	return &f
}

// StackFrame captures a specific frame in the call stack, skipping the
// specified number of stack levels above the caller.
//
// Parameters:
//   - skip: number of stack frames to skip (0 = caller, 1 = caller's caller, etc.)
//
// Returns nil if skip is negative, if the stack doesn't have enough frames,
// or if capture fails. Useful for creating stack-aware error reporting
// utilities.
//
// Example:
//
//	// Get the frame 2 levels up the stack
//	frame := StackFrame(2)
//	if frame != nil {
//	    log.Printf("Error originated from %s", frame.Name())
//	}
func StackFrame(skip int) *Frame {
	var pcs [1]uintptr

	if callers, ok := getCallers(skip, pcs[:]); ok {
		f := frameForPC(callers[0])
		return &f
	}

	return nil
}

// StackTrace captures a complete call stack starting from the specified
// skip level. The resulting Stack contains frames ordered from most recent
// to oldest call.
//
// Parameters:
//   - skip: number of initial stack frames to skip before capture begins
//
// Returns an empty Stack if skip is negative, if capture fails, or if there
// are insufficient frames. The capture holds at most MaxDepth (32) frames,
// counted after the skip.
//
// This function is commonly used for error reporting, debugging, and logging
// where complete call context is needed.
//
// Example:
//
//	// Capture stack excluding this function and its caller
//	stack := StackTrace(2)
//	for i, frame := range stack {
//	    fmt.Printf("[%d] %s at %s", i, frame.Name(), frame.FileLine())
//	}
func StackTrace(skip int) Stack {
	var pcs [MaxDepth]uintptr
	var st Stack

	if callers, ok := getCallers(skip, pcs[:]); ok {
		frames := make([]Frame, 0, len(callers))

		for _, pc := range callers {
			frames = append(frames, frameForPC(pc))
		}

		st = Stack(frames)
	}

	return st
}

// getCallers fills pcs with the program counters above the function that
// called it, skipping skip of them first. skip counts as it does for
// StackFrame and StackTrace: 0 is that function's own caller, 1 the caller
// above it.
//
// The buffer belongs to the caller, so one frame's worth serves where only
// one frame is wanted, and the result does not escape. Its length caps the
// capture after the skip, and a stack too short to reach skip reports
// false. So does a negative skip, which is neither clamped to zero nor
// counted from the end, and a skip too large to add the frames below to.
//
// The 3 added to skip accounts for runtime.Callers itself, getCallers, and
// the function that called it, so getCallers must be called directly by the
// one whose callers are wanted.
func getCallers(skip int, pcs []uintptr) ([]uintptr, bool) {
	if skip < 0 || 3+skip < 0 {
		return nil, false
	}

	n := runtime.Callers(3+skip, pcs)
	if n == 0 {
		return nil, false
	}

	return pcs[:n], true
}
