//go:build darwin && arm64

package projectRecords

import (
	"path/filepath"
)

func managedFiles(s installation, fresh bool) error {
	dirs := map[string]bool{}
	for _, name := range []string{s.Journal, s.Records, s.Control} {
		parent := filepath.Dir(name)
		resolved, err := filepath.EvalSymlinks(parent)
		if err != nil || resolved != parent || dirs[parent] || !filepath.IsAbs(name) || filepath.Clean(name) != name {
			return errInstallation
		}
		dirs[parent] = true
		if err = privatePath(parent, true); err != nil {
			return err
		}
		if err = managedFile(name, fresh); err != nil {
			return err
		}
	}
	return nil
}
