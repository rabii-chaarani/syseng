//go:build darwin && arm64

package projectRecords

import "os"

func createFirstStores(s installation) error {
	return createManagedFiles(s.Control, s.Journal, s.Records)
}

func createManagedFiles(paths ...string) error {
	for _, path := range paths {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		if err = file.Close(); err != nil {
			return err
		}
	}
	return nil
}
