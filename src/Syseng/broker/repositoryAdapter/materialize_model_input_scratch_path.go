package repositoryAdapter

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func canonicalModelInputParent(requested string) (string, error) {
	absolute, err := filepath.Abs(requested)
	if err != nil {
		return "", fmt.Errorf("resolve model input scratch parent: %w", err)
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", fmt.Errorf("canonicalize model input scratch parent: %w", err)
	}
	return filepath.Abs(canonical)
}

func checkModelInputScratchPermissions(parent string) error {
	info, err := os.Lstat(parent)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		if err == nil {
			err = errors.New("path is not a directory")
		}
		return fmt.Errorf("model input scratch parent is unavailable: %w", err)
	}
	if info.Mode().Perm()&0o022 != 0 {
		return errors.New("model input scratch parent is writable by other users")
	}
	return nil
}
