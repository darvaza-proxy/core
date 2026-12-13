//go:build tinygo

package core_test

// canCaptureStack is false: TinyGo's runtime reports no call frames, so
// every captured stack is empty.
const canCaptureStack = false
