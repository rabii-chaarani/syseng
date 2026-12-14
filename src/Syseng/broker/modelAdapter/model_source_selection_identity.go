package modeladapter

import (
	"errors"
	"os"
	"path/filepath"
)

type sourceSelectionFiles struct {
	root   os.FileInfo
	parent os.FileInfo
	entry  os.FileInfo
}

func sourceSelectionIdentity(root, path string) (sourceSelectionFiles, error) {
	directory, directoryErr := os.Lstat(root)
	parent, parentErr := os.Lstat(filepath.Dir(path))
	entry, entryErr := os.Lstat(path)
	if directoryErr != nil || parentErr != nil || entryErr != nil ||
		!directory.IsDir() || !parent.IsDir() || !entry.Mode().IsRegular() {
		return sourceSelectionFiles{}, errors.New("source generation read requires a verified root and regular canonical entry")
	}
	return sourceSelectionFiles{root: directory, parent: parent, entry: entry}, nil
}
