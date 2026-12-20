package repositoryAdapter

import (
	"context"
	"fmt"
	"io/fs"
)

func (reader *ImmutableGitReader) modelInputOwnerTree(ctx context.Context, snapshot gitSnapshot, components []string, entryPath string) (string, error) {
	treeID, err := reader.descendModelInputTree(ctx, snapshot, components[:len(components)-1], entryPath)
	if err != nil {
		return "", err
	}
	if err := reader.requireRegularModelEntry(ctx, snapshot, treeID, components[len(components)-1], entryPath); err != nil {
		return "", err
	}
	return treeID, nil
}

func (reader *ImmutableGitReader) requireRegularModelEntry(ctx context.Context, snapshot gitSnapshot, treeID, name, entryPath string) error {
	entry, found, err := reader.findModelGitTreeEntry(ctx, snapshot, treeID, name)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("committed model entry %q: %w", entryPath, fs.ErrNotExist)
	}
	if entry.typeName != "blob" || (entry.mode != "100644" && entry.mode != "100755") {
		return fmt.Errorf("model entry %q is not a regular committed source (mode %s, type %s)", entryPath, entry.mode, entry.typeName)
	}
	return nil
}
