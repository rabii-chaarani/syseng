package repositoryAdapter

import (
	"context"
	"errors"
	"io/fs"
	"os"
)

type modelInputScratch struct {
	path     string
	identity fs.FileInfo
	root     *os.Root
}

func modelInputScratchParent(ctx context.Context, reader *ImmutableGitReader, snapshot gitSnapshot, requested string) (modelInputScratch, error) {
	if requested == "" {
		return modelInputScratch{}, errors.New("model input scratch parent is required")
	}
	parent, err := canonicalModelInputParent(requested)
	if err != nil {
		return modelInputScratch{}, err
	}
	if err := checkModelInputScratchPermissions(parent); err != nil {
		return modelInputScratch{}, err
	}
	protected, err := reader.modelInputProtectedIdentities(ctx, snapshot)
	if err != nil {
		return modelInputScratch{}, err
	}
	if err := rejectProtectedScratchAncestors(parent, protected); err != nil {
		return modelInputScratch{}, err
	}
	return openModelInputScratch(parent, protected)
}
