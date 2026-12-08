package repositoryAdapter

import (
	"context"
	"fmt"
	"io/fs"
)

// Only a successful tree read can establish that the requested path is absent.
var errCommittedGitPathAbsent = fmt.Errorf("path is absent from the committed tree: %w", fs.ErrNotExist)

func (reader *ImmutableGitReader) readCommittedPath(ctx context.Context, snapshot gitSnapshot, relativePath string, components []string) ([]byte, error) {
	treeID := snapshot.treeID
	for index, component := range components {
		entry, found, err := reader.findEntryInTree(ctx, snapshot, treeID, component)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, fmt.Errorf("committed repository path %q: %w", relativePath, errCommittedGitPathAbsent)
		}
		if index == len(components)-1 {
			return reader.readRegularGitBlob(ctx, snapshot, entry, relativePath)
		}
		if !isGitTreeEntry(entry) {
			return nil, fmt.Errorf("unsupported non-tree Git entry at %q (mode %s, type %s)", component, entry.mode, entry.typeName)
		}
		treeID = entry.objectID
	}
	return nil, fmt.Errorf("invalid empty repository path %q: %w", relativePath, fs.ErrInvalid)
}

func (reader *ImmutableGitReader) findEntryInTree(ctx context.Context, snapshot gitSnapshot, treeID, component string) (gitTreeEntry, bool, error) {
	data, err := reader.gitOutput(ctx, snapshot, "ls-tree", "-z", "--full-tree", treeID)
	if err != nil {
		return gitTreeEntry{}, false, fmt.Errorf("read committed Git tree: %w", err)
	}
	entry, found, err := findGitTreeEntry(data, component)
	if err != nil {
		return gitTreeEntry{}, false, err
	}
	return entry, found, nil
}
