// Command fix_whitespace normalises the whitespace of the files it is
// given, in place. It removes a UTF-8 BOM, the whitespace at the end of
// each line and the empty lines at the end of the file, and ends the last
// line with a newline. A file holding only whitespace becomes empty.
//
// Usage: fix_whitespace [--] file...
//
// It uses the standard library alone, so that go run can build it in any
// module, without the workspace or a dependency to resolve.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// exit ends the program. Tests replace it to see the exit code.
var exit = os.Exit

func main() {
	exit(Run(os.Args[1:], os.Stderr))
}

// Run fixes the files its arguments name and returns the exit code: 0 on
// success or a request for help, 1 if a file couldn't be fixed and 2 if
// the arguments are wrong. Messages go to stderr.
func Run(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("fix_whitespace", flag.ContinueOnError)
	flags.SetOutput(stderr)

	err := flags.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case err != nil:
		return 2
	}

	if err := FixFiles(flags.Args()); err != nil {
		_, _ = fmt.Fprintln(stderr, "fix_whitespace:", err)
		return 1
	}
	return 0
}
