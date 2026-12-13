//go:build !tinygo

package core_test

// canCaptureStack tells whether the runtime reports call frames, so a
// test can state the stack it captured.
const canCaptureStack = true
