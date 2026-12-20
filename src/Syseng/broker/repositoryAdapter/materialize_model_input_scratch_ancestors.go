package repositoryAdapter

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func rejectProtectedScratchAncestors(parent string, protected []fs.FileInfo) error {
	for current := parent; ; current = filepath.Dir(current) {
		info, err := os.Stat(current)
		if err != nil || !info.IsDir() {
			if err == nil {
				err = errors.New("path is not a directory")
			}
			return fmt.Errorf("inspect scratch ancestor %q: %w", current, err)
		}
		if containsPhysicalIdentity(protected, info) {
			return errors.New("model input scratch parent is inside the registered project or Git objects")
		}
		if filepath.Dir(current) == current {
			return nil
		}
	}
}

func containsPhysicalIdentity(identities []fs.FileInfo, candidate fs.FileInfo) bool {
	for _, identity := range identities {
		if os.SameFile(candidate, identity) {
			return true
		}
	}
	return false
}
