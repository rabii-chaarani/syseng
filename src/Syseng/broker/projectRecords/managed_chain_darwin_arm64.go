package projectRecords

import "path/filepath"

// Refuse traversal through another user's writable directory even when
// the immediate parent is private. Each component is examined via Lstat.
func checkManagedChain(path string) error {
	if !filepath.IsAbs(path) {
		return errInstallation
	}
	for {
		if !safeManagedDirectory(path) {
			return errInstallation
		}
		if path == "/" {
			return nil
		}
		path = filepath.Dir(path)
	}
}
