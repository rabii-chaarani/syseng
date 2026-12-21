package modeladapter

import (
	"errors"
	"fmt"
	"path/filepath"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) scaffoldEntry(selected bc.BoundModelSelection) (string, string, error) {
	if a.Scope.ProjectId == "" || a.Scope.SnapshotId == "" || selected.Scope != a.Scope {
		return "", "", errors.New("scaffold selection scope does not match the configured snapshot")
	}
	root, err := a.snapshotRoot()
	if err != nil {
		return "", "", err
	}
	entry, err := cleanModelPath(selected.ModelEntry)
	if err != nil {
		return "", "", fmt.Errorf("invalid bound scaffold model entry: %w", err)
	}
	entry = filepath.ToSlash(entry)
	if entry != selected.ModelEntry {
		return "", "", errors.New("scaffold model entry does not match its canonical selection")
	}
	return root, entry, nil
}

func readScaffoldEntry(root, entry string) error {
	if err := validateBoundModelEntry(root, entry); err != nil {
		return err
	}
	return readBoundModelEntry(root, entry)
}
