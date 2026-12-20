package projectRecords

import "os"

// A private rollback journal can be present after interruption. Reject a
// foreign path before SQLite sees it. This installation never uses WAL.
func checkManagedSidecars(name string) error {
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		path := name + suffix
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			continue
		}
		if suffix != "-journal" || privatePath(path, false) != nil {
			return errInstallation
		}
	}
	return nil
}
