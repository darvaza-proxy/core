package core

// NewFrameForTest returns a Frame with the given name, file and line,
// and a zero program counter and entry point.
func NewFrameForTest(name, file string, line int) *Frame {
	return &Frame{name: name, file: file, line: line}
}

// NewStackForTest returns a Stack of frames named by names, top first,
// with no file or line.
func NewStackForTest(names ...string) Stack {
	stack := make(Stack, 0, len(names))
	for _, name := range names {
		stack = append(stack, Frame{name: name})
	}
	return stack
}

// FrameEntryForTest returns the entry point of the function f runs in,
// which a frame inlined into its caller shares with that caller's frame.
func FrameEntryForTest(f Frame) uintptr {
	return f.entry
}
