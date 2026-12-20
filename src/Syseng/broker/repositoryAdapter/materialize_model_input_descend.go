package repositoryAdapter

import (
	"context"
	"fmt"
	"io/fs"
)

func (reader *ImmutableGitReader) descendModelInputTree(ctx context.Context, snapshot gitSnapshot, components []string, entryPath string) (string, error) {
	treeID := snapshot.treeID
	for _, component := range components {
		entry, found, err := reader.findModelGitTreeEntry(ctx, snapshot, treeID, component)
		if err != nil {
			return "", err
		}
		if !found {
			return "", fmt.Errorf("committed model entry %q: %w", entryPath, fs.ErrNotExist)
		}
		if !isGitTreeEntry(entry) {
			return "", fmt.Errorf("model entry parent %q is not a Git tree", component)
		}
		treeID = entry.objectID
	}
	return treeID, nil
}
