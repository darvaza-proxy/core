//go:build tinygo

package core

// canCaptureStack is false: TinyGo's runtime reports no call frames,
// so every stack captured here is empty.
const canCaptureStack = false

// Here returns an empty Frame: TinyGo's runtime reports no call frames,
// so there is nothing to capture.
func Here() *Frame { return &Frame{} }

// StackFrame returns nil: TinyGo's runtime reports no call frames.
func StackFrame(_ int) *Frame { return nil }

// StackTrace returns an empty Stack: TinyGo's runtime reports no call
// frames.
func StackTrace(_ int) Stack { return nil }
