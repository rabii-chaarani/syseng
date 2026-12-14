package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func (s snapshot) observe(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	if d.IsDir() {
		if strings.HasPrefix(d.Name(), ".") || d.Name() == "__pycache__" {
			return filepath.SkipDir
		}
		return nil
	}
	if d.Name() == ".DS_Store" || strings.Contains(d.Name(), ".sqlite") || strings.HasSuffix(path, ".pyc") {
		return nil
	}
	if d.Type()&os.ModeSymlink != 0 {
		return fmt.Errorf("unverified symlink: %s", path)
	}
	return s.readSource(path)
}
