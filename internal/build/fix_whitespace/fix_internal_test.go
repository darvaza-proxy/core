package main

import (
	"os"
	"path/filepath"
	"testing"

	"darvaza.org/core"
)

func TestReplaceFileError(t *testing.T) {
	t.Run("no directory", runTestReplaceFileNoDirectory)
	t.Run("rename refused", runTestReplaceFileRenameRefused)
}

func runTestReplaceFileNoDirectory(t *testing.T) {
	name := filepath.Join(t.TempDir(), "missing", "file.txt")

	err := replaceFile(name, []byte("a\n"), FileModeForTest)
	core.AssertErrorIs(t, err, os.ErrNotExist, "replace")
}

// runTestReplaceFileRenameRefused names a directory, which a file can't
// replace, and checks that the temporary file is removed.
func runTestReplaceFileRenameRefused(t *testing.T) {
	name := filepath.Join(t.TempDir(), "directory")
	core.AssertMustNoError(t, os.Mkdir(name, DirModeForTest), "mkdir")

	core.AssertError(t, replaceFile(name, []byte("a\n"), FileModeForTest), "replace")

	entries, err := os.ReadDir(filepath.Dir(name))
	core.AssertMustNoError(t, err, "read directory")
	core.AssertEqual(t, 1, len(entries), "files")
}
