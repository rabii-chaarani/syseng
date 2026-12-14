package repositoryAdapter

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func removeVerifiedEmptyRoot(parent *os.Root, name string, identity fs.FileInfo) error {
	current, err := parent.Lstat(name)
	if err != nil || !current.IsDir() || current.Mode()&os.ModeSymlink != 0 || !os.SameFile(identity, current) {
		return errors.New("created model input root identity is unestablished; cleanup skipped")
	}
	if err := parent.Remove(name); err != nil {
		return fmt.Errorf("remove empty created model input root: %w", err)
	}
	return nil
}
