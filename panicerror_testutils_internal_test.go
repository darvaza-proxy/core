package core

// NewPanicPayloadForTest builds a *PanicError whose stack starts here,
// apart from any stack Panic would capture.
func NewPanicPayloadForTest() *PanicError {
	return NewPanicError(0, ErrSentinelForTest)
}

// NewPanicErrorWithStackForTest builds a *PanicError carrying payload
// and the given stack, in place of one captured from the runtime.
func NewPanicErrorWithStackForTest(payload any, stack Stack) *PanicError {
	return &PanicError{payload: payload, stack: stack}
}
