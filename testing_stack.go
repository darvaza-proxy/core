package core

import (
	"fmt"
	"strings"
)

// AssertTopFrame fails the test unless v carries a call stack whose top
// frame is the function want, as [Frame.FuncName] names it less the
// "[...]" decoration of a generic function. v is taken as any so a
// recovered panic value, or the error [Catch] returns, can be passed as
// it is; it fails when v is nil, is not a [CallStacker], or carries an
// empty stack. Under TinyGo, whose runtime reports no call frames, an
// empty stack passes instead. The stack of a panic raised by [Panic], or
// of the error [Catch] returns, starts at the function that panicked.
// The name parameter can include printf-style formatting.
// Returns true if the assertion passed, false otherwise.
//
// Example usage:
//
//	defer func() {
//		AssertTopFrame(t, recover(), "callPanic", "panic stack")
//	}()
//	callPanic(err)
func AssertTopFrame(t T, v any, want, name string, args ...any) bool {
	t.Helper()
	ok, format, value := checkTopFrame(v, want, canCaptureStack)
	if ok {
		doLog(t, name, args, format, value)
	} else {
		doError(t, name, args, format, value)
	}
	return ok
}

// checkTopFrame tells whether the stack v carries starts at want, with
// the format and value AssertTopFrame reports. The top frame is named
// by [Frame.FuncName], without a generic function's "[...]". Where
// frames are not captured, an empty stack passes unchecked.
//
//revive:disable-next-line:flag-parameter // whether the build captures frames
func checkTopFrame(v any, want string,
	captured bool) (ok bool, format, value string) {
	if IsNil(v) {
		return false, "%s", "expected a call stack, got nil"
	}

	cs, isStacker := v.(CallStacker)
	if !isStacker {
		return false, "expected a CallStacker, got %s", TypeNameOf(v)
	}

	stack := cs.CallStack()
	switch {
	case len(stack) == 0 && !captured:
		return true, "%s, top frame not checked", emptyCallStack
	case len(stack) == 0:
		return false, "%s", emptyCallStack
	default:
		got := strings.TrimSuffix(stack[0].FuncName(), "[...]")
		if got != want {
			msg := fmt.Sprintf("expected top frame %q, got %q", want, got)
			return false, "%s", msg
		}
		return true, "top frame %q", got
	}
}

// emptyCallStack is what checkTopFrame reports for a stack without
// frames.
const emptyCallStack = "empty call stack"

// AssertMustTopFrame calls AssertTopFrame and t.FailNow() if the assertion
// fails.
// This is a convenience function for tests that should terminate on assertion failure.
//
// Example usage:
//
//	defer func() {
//		AssertMustTopFrame(t, recover(), "callPanic", "panic stack")
//	}()
//	callPanic(err)
func AssertMustTopFrame(t T, v any, want, name string, args ...any) {
	t.Helper()
	if !AssertTopFrame(t, v, want, name, args...) {
		t.FailNow()
	}
}
