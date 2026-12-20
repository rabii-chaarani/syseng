package repositoryAdapter

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func (reader *ImmutableGitReader) readRegularGitBlob(ctx context.Context, snapshot gitSnapshot, entry gitTreeEntry, relativePath string) ([]byte, error) {
	if entry.typeName != "blob" || (entry.mode != "100644" && entry.mode != "100755") {
		return nil, fmt.Errorf("unsupported non-regular Git entry at %q (mode %s, type %s)", relativePath, entry.mode, entry.typeName)
	}
	objectType, err := reader.gitOutput(ctx, snapshot, "cat-file", "-t", entry.objectID)
	if err != nil {
		return nil, fmt.Errorf("verify committed Git blob: %w", err)
	}
	if strings.TrimSpace(string(objectType)) != "blob" {
		return nil, fmt.Errorf("unsupported committed Git object at %q", relativePath)
	}
	contents, err := reader.gitOutput(ctx, snapshot, "cat-file", "blob", entry.objectID)
	if err != nil {
		return nil, fmt.Errorf("read committed Git blob: %w", err)
	}
	if ctx.Err() != nil {
		return nil, errors.New("Git snapshot read was cancelled")
	}
	return contents, nil
}
