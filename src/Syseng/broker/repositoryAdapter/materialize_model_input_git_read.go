package repositoryAdapter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
)

func (reader *ImmutableGitReader) findModelGitTreeEntry(ctx context.Context, snapshot gitSnapshot, treeID, name string) (gitTreeEntry, bool, error) {
	entries, err := reader.readModelGitTree(ctx, snapshot, treeID)
	if err != nil {
		return gitTreeEntry{}, false, err
	}
	for _, entry := range entries {
		if bytes.Equal(entry.name, []byte(name)) {
			return entry, true, nil
		}
	}
	return gitTreeEntry{}, false, nil
}

func (reader *ImmutableGitReader) readModelGitTree(ctx context.Context, snapshot gitSnapshot, treeID string) ([]gitTreeEntry, error) {
	objectType, err := reader.gitOutput(ctx, snapshot, "cat-file", "-t", treeID)
	if err != nil {
		return nil, fmt.Errorf("verify committed model tree object: %w", err)
	}
	if strings.TrimSpace(string(objectType)) != "tree" {
		return nil, errors.New("committed model tree reference is not a tree object")
	}
	data, err := reader.gitOutput(ctx, snapshot, "ls-tree", "-z", "--full-tree", treeID)
	if err != nil {
		return nil, fmt.Errorf("enumerate committed model tree: %w", err)
	}
	return parseModelGitTree(data, snapshot.objectFormat)
}
