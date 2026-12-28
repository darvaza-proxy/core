package main_test

import (
	"strings"
	"testing"

	"darvaza.org/core"
	whitespace "darvaza.org/core/internal/build/fix_whitespace"
)

var _ core.TestCase = exitCodeTestCase{}

// exitCodeTestCase states the exit code arguments give, and part of what is
// written to stderr.
type exitCodeTestCase struct {
	name       string
	wantStderr string
	args       []string
	wantCode   int
}

func (tc exitCodeTestCase) Name() string {
	return tc.name
}

func (tc exitCodeTestCase) Test(t *testing.T) {
	var stderr strings.Builder

	code := whitespace.Run(tc.args, &stderr)
	core.AssertEqual(t, tc.wantCode, code, "exit code")
	core.AssertContains(t, stderr.String(), tc.wantStderr, "stderr")
}

func newExitCodeTestCase(name string, args []string, wantCode int, wantStderr string) exitCodeTestCase {
	return exitCodeTestCase{
		name:       name,
		args:       args,
		wantCode:   wantCode,
		wantStderr: wantStderr,
	}
}

func exitCodeTestCases() []exitCodeTestCase {
	return []exitCodeTestCase{
		newExitCodeTestCase("help", []string{"-h"}, 0, "Usage of fix_whitespace"),
		newExitCodeTestCase("a file that fails", []string{"invalid\x00name"}, 1, "fix_whitespace: "),
		newExitCodeTestCase("unknown flag", []string{"-unknown"}, 2, "-unknown"),
	}
}

func TestRun(t *testing.T) {
	core.RunTestCases(t, exitCodeTestCases())
	t.Run("fixes a file", runTestRunFixes)
	t.Run("no files", runTestRunNoFiles)
}

func runTestRunFixes(t *testing.T) {
	var stderr strings.Builder
	name := writeTestFile(t, "file.txt", "a \n", whitespace.FileModeForTest)

	code := whitespace.Run([]string{"--", name}, &stderr)
	core.AssertEqual(t, 0, code, "exit code")
	core.AssertEqual(t, "", stderr.String(), "stderr")
	core.AssertEqual(t, "a\n", readTestFile(t, name), "text")
}

func runTestRunNoFiles(t *testing.T) {
	var stderr strings.Builder

	code := whitespace.Run(nil, &stderr)
	core.AssertEqual(t, 0, code, "exit code")
	core.AssertEqual(t, "", stderr.String(), "stderr")
}
