package repositoryAdapter

import (
	"context"
	"errors"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// ReadFile returns exact bytes from a regular committed blob in a registered
// project/commit scope. It never consults the worktree.
func (reader *ImmutableGitReader) ReadFile(ctx context.Context, scope contracts.EvidenceScope, relativePath string) ([]byte, error) {
	if reader == nil {
		return nil, errors.New("immutable Git reader is unavailable")
	}
	if ctx == nil || ctx.Err() != nil {
		return nil, errors.New("Git snapshot read was cancelled")
	}
	snapshot, ok := reader.scopes[scope]
	if !ok {
		return nil, errors.New("Git snapshot scope is not registered")
	}
	components, err := validateGitRelativePath(relativePath)
	if err != nil {
		return nil, err
	}
	return reader.readCommittedPath(ctx, snapshot, relativePath, components)
}
