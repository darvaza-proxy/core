//go:build !tinygo

package core

import "testing"

// Cover the unknown-PC branch of frameForPC: passing pc=0 makes
// frameForPC call runtime.FuncForPC(pc - 1), which returns nil and
// forces the "unknown" fallback.
func TestFrameForPCUnknown(t *testing.T) {
	f := frameForPC(0)
	AssertEqual(t, "unknown", f.Name(), "unknown PC name")
	AssertEqual(t, "unknown", f.File(), "unknown PC file")
}
