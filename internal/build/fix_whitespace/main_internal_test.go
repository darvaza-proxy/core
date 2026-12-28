package main

import (
	"os"
	"testing"

	"darvaza.org/core"
)

// TestMainExit checks that main hands Run the arguments of the program,
// without its name, and exits with the code Run returns.
func TestMainExit(t *testing.T) {
	savedArgs, savedExit := os.Args, exit
	t.Cleanup(func() {
		os.Args, exit = savedArgs, savedExit
	})

	var codes []int
	exit = func(code int) { codes = append(codes, code) }
	// Were the name passed on, the flag after it would be taken for a file.
	os.Args = []string{"fix_whitespace", "-unknown"}

	main()
	core.AssertSliceEqual(t, []int{2}, codes, "exit codes")
}
