package repositoryAdapter

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func openModelInputScratch(parent string, protected []fs.FileInfo) (modelInputScratch, error) {
	info, err := os.Stat(parent)
	if err != nil || !info.IsDir() {
		if err == nil {
			err = errors.New("path is not a directory")
		}
		return modelInputScratch{}, fmt.Errorf("model input scratch parent changed: %w", err)
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		return modelInputScratch{}, fmt.Errorf("open model input scratch parent: %w", err)
	}
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		_ = root.Close()
		return modelInputScratch{}, errors.New("model input scratch parent identity changed")
	}
	if err := rejectProtectedScratchAncestors(parent, protected); err != nil {
		_ = root.Close()
		return modelInputScratch{}, err
	}
	return modelInputScratch{path: parent, identity: opened, root: root}, nil
}
