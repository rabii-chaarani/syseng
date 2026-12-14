package repositoryAdapter

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type MaterializedModelInput struct {
	Scope        contracts.EvidenceScope
	ModelEntry   string
	SnapshotRoot string
	Files        []ModelInputFile

	rootName       string
	rootPath       string
	rootIdentity   fs.FileInfo
	parentIdentity fs.FileInfo
	parentRoot     *os.Root
	root           *os.Root
	closeMu        sync.Mutex
	closed         bool
	closeErr       error
}

type ModelInputFile struct {
	Path   string
	Mode   string
	BlobID string
}

type modelInputSource struct {
	path  string
	entry gitTreeEntry
}

func (reader *ImmutableGitReader) MaterializeModelInput(ctx context.Context, scope contracts.EvidenceScope, entryPath, scratchParent string) (*MaterializedModelInput, error) {
	snapshot, err := reader.modelInputSnapshot(ctx, scope)
	if err != nil {
		return nil, err
	}
	parent, err := modelInputScratchParent(ctx, reader, snapshot, scratchParent)
	if err != nil {
		return nil, err
	}
	sources, err := reader.modelInputSources(ctx, snapshot, entryPath)
	if err != nil {
		return nil, errors.Join(err, parent.root.Close())
	}
	return reader.copyMaterializedModelInput(ctx, scope, snapshot, entryPath, parent, sources)
}

func (reader *ImmutableGitReader) modelInputSnapshot(ctx context.Context, scope contracts.EvidenceScope) (gitSnapshot, error) {
	if reader == nil {
		return gitSnapshot{}, errors.New("immutable Git reader is unavailable")
	}
	if ctx == nil {
		return gitSnapshot{}, errors.New("model input materialization requires a context")
	}
	if err := ctx.Err(); err != nil {
		return gitSnapshot{}, err
	}
	snapshot, ok := reader.scopes[scope]
	if !ok {
		return gitSnapshot{}, errors.New("Git snapshot scope is not registered")
	}
	if err := snapshot.verifyRepository(); err != nil {
		return gitSnapshot{}, fmt.Errorf("verify registered Git snapshot: %w", err)
	}
	return snapshot, nil
}
