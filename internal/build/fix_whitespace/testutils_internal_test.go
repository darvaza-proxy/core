package main

import "io/fs"

// Modes of the files and directories the tests create.
const (
	FileModeForTest       fs.FileMode = 0o644
	ExecutableModeForTest fs.FileMode = 0o755
	UnreadableModeForTest fs.FileMode = 0o000
	DirModeForTest        fs.FileMode = 0o750
)
