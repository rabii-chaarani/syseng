//go:build darwin && arm64

package projectRecords

import (
	"path/filepath"
)

func managedFiles(s installation, fresh bool) error {
	if !installedStorePaths(s) {
		return errInstallation
	}
	return validateManagedFiles(s, fresh)
}

func validateManagedFiles(s installation, fresh bool) error {
	var dirs managedParents
	for _, name := range []string{s.Journal, s.Records, s.Control} {
		parent := filepath.Dir(name)
		if !filepath.IsAbs(name) || filepath.Clean(name) != name {
			return errInstallation
		}
		if err := dirs.add(parent); err != nil {
			return err
		}
		if err := checkManagedChain(parent); err != nil {
			return err
		}
		if err := privatePath(parent, true); err != nil {
			return err
		}
		if err := managedFile(name, fresh); err != nil {
			return err
		}
	}
	return nil
}
