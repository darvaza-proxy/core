//go:build tinygo

package core_test

import (
	"testing"

	"darvaza.org/core"
)

func TestHere(t *testing.T) {
	f := core.Here()
	core.AssertMustNotNil(t, f, "Here")
	core.AssertEqual(t, core.Frame{}, *f, "Here")
}

func TestStackFrame(t *testing.T) {
	core.AssertNil(t, core.StackFrame(0), "StackFrame(0)")
}

func TestStackTrace(t *testing.T) {
	core.AssertEqual(t, 0, len(core.StackTrace(0)), "StackTrace(0) depth")
}
