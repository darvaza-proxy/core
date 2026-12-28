package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	bom        = "\xef\xbb\xbf"
	whitespace = " \t\n\v\f\r"
)

// FixFiles fixes each file in turn, stopping at the first error.
func FixFiles(names []string) error {
	for _, name := range names {
		if err := FixFile(name); err != nil {
			return err
		}
	}
	return nil
}

// FixFile fixes a file, writing it only if its content changes. It skips
// what isn't a regular file, and a file that no longer exists, as find
// can list one that is gone by the time it is read.
func FixFile(name string) error {
	data, info, err := readFile(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err
	}

	fixed := Fix(data)
	if bytes.Equal(data, fixed) {
		return nil
	}
	return replaceFile(name, fixed, info.Mode())
}

// readFile returns the content of a file and what os.Stat says of it. The
// content is empty, which leaves nothing to fix, if it isn't a regular file.
func readFile(name string) ([]byte, fs.FileInfo, error) {
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, info, err
	}

	data, err := os.ReadFile(name)
	return data, info, err
}

// Fix returns the text with its whitespace normalised.
func Fix(data []byte) []byte {
	data = bytes.TrimPrefix(data, []byte(bom))

	out := make([]byte, 0, len(data)+1)
	for line := range bytes.Lines(data) {
		out = append(out, bytes.TrimRight(line, whitespace)...)
		out = append(out, '\n')
	}

	out = bytes.TrimRight(out, "\n")
	if len(out) == 0 {
		return out
	}
	return append(out, '\n')
}

// replaceFile writes a new file beside the named one and renames it into
// place, so a failed write leaves the original as it was.
func replaceFile(name string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), "fix_whitespace.*")
	if err != nil {
		return err
	}

	_, err = tmp.Write(data)
	err = errors.Join(err, tmp.Close())
	if err == nil {
		err = os.Chmod(tmp.Name(), mode)
	}
	if err == nil {
		err = os.Rename(tmp.Name(), name)
	}
	if err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}
