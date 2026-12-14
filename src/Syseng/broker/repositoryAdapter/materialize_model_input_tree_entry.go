package repositoryAdapter

import (
	"context"
	"fmt"
)

func (reader *ImmutableGitReader) modelInputTreeEntry(ctx context.Context, snapshot gitSnapshot, path string, entry gitTreeEntry) ([]modelInputSource, error) {
	if isGitTreeEntry(entry) {
		return reader.walkModelInputTree(ctx, snapshot, entry.objectID, path)
	}
	if entry.typeName == "commit" || entry.mode == "160000" {
		return nil, fmt.Errorf("Git submodule is not supported in model source tree at %q", path)
	}
	return modelInputTreeBlob(path, entry)
}
