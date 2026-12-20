//go:build darwin && arm64

package projectRecords

import "os"

func managedFile(name string, fresh bool) error {
	if !fresh {
		if err := privatePath(name, false); err != nil {
			return err
		}
		return checkManagedSidecars(name)
	}
	for _, suffix := range []string{"", "-journal", "-shm", "-wal"} {
		if _, err := os.Lstat(name + suffix); !os.IsNotExist(err) {
			return errInstallation
		}
	}
	return nil
}
