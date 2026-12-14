package repositoryAdapter

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

func (reader *ImmutableGitReader) modelInputSources(ctx context.Context, snapshot gitSnapshot, entryPath string) ([]modelInputSource, error) {
	components, ownerPath, err := modelInputEntryPath(entryPath)
	if err != nil {
		return nil, err
	}
	ownerTreeID, err := reader.modelInputOwnerTree(ctx, snapshot, components, entryPath)
	if err != nil {
		return nil, err
	}
	sources, err := reader.walkModelInputTree(ctx, snapshot, ownerTreeID, ownerPath)
	if err != nil {
		return nil, err
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].path < sources[j].path })
	if !containsModelInputPath(sources, entryPath) {
		return nil, fmt.Errorf("committed model entry %q is not eligible: %w", entryPath, fs.ErrNotExist)
	}
	return sources, nil
}

func modelInputEntryPath(entryPath string) ([]string, string, error) {
	components, err := validateGitRelativePath(entryPath)
	if err != nil {
		return nil, "", err
	}
	if !strings.EqualFold(filepath.Ext(entryPath), ".sysml") {
		return nil, "", fmt.Errorf("model entry %q is not a SysML source: %w", entryPath, fs.ErrInvalid)
	}
	return components, strings.Join(components[:len(components)-1], "/"), nil
}
