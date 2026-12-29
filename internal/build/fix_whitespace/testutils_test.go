package main_test

import (
	"os"
	"path/filepath"
	"testing"

	"darvaza.org/core"
)

// writeTestFile writes a file into a directory of its own.
func writeTestFile(t *testing.T, name, text string, mode os.FileMode) string {
	t.Helper()
	name = filepath.Join(t.TempDir(), name)
	err := os.WriteFile(name, []byte(text), mode)
	core.AssertMustNoError(t, err, "write")
	return name
}

func readTestFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	core.AssertMustNoError(t, err, "read")
	return string(data)
}

func statTestFile(t *testing.T, name string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(name)
	core.AssertMustNoError(t, err, "stat")
	return info
}

func countTestFiles(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	core.AssertMustNoError(t, err, "read directory")
	return len(entries)
}
