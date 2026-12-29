package main_test

// cspell:words xbfa

import (
	"os"
	"path/filepath"
	"testing"

	"darvaza.org/core"
	whitespace "darvaza.org/core/internal/build/fix_whitespace"
)

var _ core.TestCase = fixTestCase{}

// fixTestCase states what the text of a file becomes.
type fixTestCase struct {
	name string
	text string
	want string
}

func (tc fixTestCase) Name() string {
	return tc.name
}

func (tc fixTestCase) Test(t *testing.T) {
	got := string(whitespace.Fix([]byte(tc.text)))
	core.AssertEqual(t, tc.want, got, "fixed")

	again := string(whitespace.Fix([]byte(got)))
	core.AssertEqual(t, tc.want, again, "fixed again")
}

func newFixTestCase(name, text, want string) fixTestCase {
	return fixTestCase{
		name: name,
		text: text,
		want: want,
	}
}

func fixTestCases() []fixTestCase {
	return []fixTestCase{
		newFixTestCase("clean", "a\nb\n", "a\nb\n"),
		newFixTestCase("empty", "", ""),
		newFixTestCase("only whitespace", " \n\t\n\n", ""),
		newFixTestCase("BOM", "\xef\xbb\xbfa\n", "a\n"),
		newFixTestCase("only a BOM", "\xef\xbb\xbf", ""),
		newFixTestCase("trailing whitespace", "a \nb\t\v\f\n", "a\nb\n"),
		newFixTestCase("inner whitespace", "\ta b\n", "\ta b\n"),
		newFixTestCase("CRLF", "a\r\nb\r\n", "a\nb\n"),
		newFixTestCase("inner CR", "a\rb\n", "a\rb\n"),
		newFixTestCase("empty lines at the start", "\n\na\n", "\n\na\n"),
		newFixTestCase("empty lines within", "a\n\n\nb\n", "a\n\n\nb\n"),
		newFixTestCase("empty lines at the end", "a\n \n\n", "a\n"),
		newFixTestCase("no final newline", "a\nb", "a\nb\n"),
		newFixTestCase("last line not UTF-8", "a \n\xff\xfe\n", "a\n\xff\xfe\n"),
		newFixTestCase("NUL", "a \n\x00b\n", "a\n\x00b\n"),
	}
}

func TestFix(t *testing.T) {
	core.RunTestCases(t, fixTestCases())
}

func TestFixFiles(t *testing.T) {
	t.Run("rewrites", runTestFixFilesRewrites)
	t.Run("leaves a clean file", runTestFixFilesClean)
	t.Run("skips a directory", runTestFixFilesDirectory)
	t.Run("skips a missing file", runTestFixFilesMissing)
	t.Run("stops at an error", runTestFixFilesError)
	t.Run("stops at an unreadable file", runTestFixFilesUnreadable)
}

func runTestFixFilesRewrites(t *testing.T) {
	first := writeTestFile(t, "first.txt", "a \n", whitespace.FileModeForTest)
	second := writeTestFile(t, "second.sh", "b", whitespace.ExecutableModeForTest)
	before := statTestFile(t, second)

	core.AssertMustNoError(t, whitespace.FixFiles([]string{first, second}), "fix")

	core.AssertEqual(t, "a\n", readTestFile(t, first), "first")
	core.AssertEqual(t, "b\n", readTestFile(t, second), "second")

	after := statTestFile(t, second)
	core.AssertEqual(t, before.Mode(), after.Mode(), "mode")
	core.AssertEqual(t, 1, countTestFiles(t, filepath.Dir(second)), "files")
}

func runTestFixFilesClean(t *testing.T) {
	name := writeTestFile(t, "clean.txt", "a\n", whitespace.FileModeForTest)
	before := statTestFile(t, name)
	// On Windows, a FileInfo looks up which file it is about when SameFile
	// first asks. Ask now, so before stays about the original.
	core.AssertMustTrue(t, os.SameFile(before, before), "baseline")

	core.AssertMustNoError(t, whitespace.FixFiles([]string{name}), "fix")

	after := statTestFile(t, name)
	core.AssertEqual(t, "a\n", readTestFile(t, name), "text")
	core.AssertTrue(t, os.SameFile(before, after), "same file")
}

func runTestFixFilesDirectory(t *testing.T) {
	core.AssertNoError(t, whitespace.FixFiles([]string{t.TempDir()}), "fix")
}

func runTestFixFilesMissing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	name := writeTestFile(t, "after.txt", "a \n", whitespace.FileModeForTest)

	core.AssertNoError(t, whitespace.FixFiles([]string{missing, name}), "fix")
	core.AssertEqual(t, "a\n", readTestFile(t, name), "file after it")
}

func runTestFixFilesError(t *testing.T) {
	name := writeTestFile(t, "after.txt", "a \n", whitespace.FileModeForTest)

	core.AssertError(t, whitespace.FixFiles([]string{"invalid\x00name", name}), "fix")
	core.AssertEqual(t, "a \n", readTestFile(t, name), "file after it")
}

func runTestFixFilesUnreadable(t *testing.T) {
	unreadable := writeTestFile(t, "unreadable.txt", "a \n", whitespace.UnreadableModeForTest)
	if _, err := os.ReadFile(unreadable); err == nil {
		t.Skip("permissions don't stop this user or platform from reading")
	}
	name := writeTestFile(t, "after.txt", "a \n", whitespace.FileModeForTest)

	err := whitespace.FixFiles([]string{unreadable, name})
	core.AssertErrorIs(t, err, os.ErrPermission, "fix")
	core.AssertEqual(t, "a \n", readTestFile(t, name), "file after it")
}
