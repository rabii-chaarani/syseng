package repositoryAdapter

import (
	"context"
	"fmt"
)

func (reader *ImmutableGitReader) walkModelInputTree(ctx context.Context, snapshot gitSnapshot, treeID, prefix string) ([]modelInputSource, error) {
	entries, err := reader.readModelGitTree(ctx, snapshot, treeID)
	if err != nil {
		return nil, err
	}
	var sources []modelInputSource
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		path := modelInputTreePath(prefix, string(entry.name))
		children, err := reader.modelInputTreeEntry(ctx, snapshot, path, entry)
		if err != nil {
			return nil, err
		}
		sources = append(sources, children...)
	}
	return sources, nil
}

func modelInputTreePath(parent, name string) string {
	if parent == "" {
		return name
	}
	return fmt.Sprintf("%s/%s", parent, name)
}
