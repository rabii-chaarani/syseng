package repositoryAdapter

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func verifyOpenedModelRoot(parent, root *os.Root, name string, identity fs.FileInfo) error {
	opened, err := root.Stat(".")
	if err != nil {
		return fmt.Errorf("inspect opened model input root: %w", err)
	}
	current, err := parent.Lstat(name)
	if err != nil {
		return fmt.Errorf("inspect created model input root entry: %w", err)
	}
	if !current.IsDir() || current.Mode()&os.ModeSymlink != 0 || !os.SameFile(identity, opened) || !os.SameFile(identity, current) {
		return errors.New("opened root identity does not match the created directory")
	}
	return nil
}
