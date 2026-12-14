package repositoryAdapter

import (
	"fmt"
	"os"
	"path/filepath"
)

func hasPhysicalAncestor(directory, expectedAncestor string) (bool, error) {
	ancestor, err := os.Stat(expectedAncestor)
	if err != nil {
		return false, fmt.Errorf("inspect the registered repository ancestry: %w", err)
	}
	// Case aliases can identify the same directory on the host filesystem.
	for current := directory; ; current = filepath.Dir(current) {
		info, err := os.Stat(current)
		if err != nil {
			return false, fmt.Errorf("verify Go module scratch ancestry: %w", err)
		}
		if os.SameFile(info, ancestor) {
			return true, nil
		}
		if filepath.Dir(current) == current {
			return false, nil
		}
	}
}

func sameModulePath(expected, actual string) bool {
	expectedInfo, err := os.Lstat(expected)
	if err != nil {
		return false
	}
	actualInfo, err := os.Lstat(actual)
	return err == nil && os.SameFile(expectedInfo, actualInfo)
}
