package repositoryAdapter

import (
	"context"
	"errors"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// ResolveSelection implements the existing repository selection resolver
// contract. The returned scope contains the authenticated project and
// registered direct commit ID.
func (reader *ImmutableGitReader) ResolveSelection(ctx context.Context, call contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
	if reader == nil {
		return contracts.EvidenceScope{}, errors.New("immutable Git reader is unavailable")
	}
	if ctx == nil || ctx.Err() != nil {
		return contracts.EvidenceScope{}, errors.New("repository selection was cancelled")
	}
	if !validGitSelectionExchange(call.Exchange) || !validGitSelectionCaller(call.Caller) {
		return contracts.EvidenceScope{}, errors.New("repository selection caller or exchange is invalid")
	}
	snapshot, ok := reader.selections[gitSelectionKey{projectID: call.Caller.ProjectId, key: call.SnapshotKey}]
	if !ok {
		return contracts.EvidenceScope{}, errors.New("repository selection is not registered for the authenticated project")
	}
	if ctx.Err() != nil {
		return contracts.EvidenceScope{}, errors.New("repository selection was cancelled")
	}
	if err := snapshot.verifyRepository(); err != nil {
		return contracts.EvidenceScope{}, err
	}
	return contracts.EvidenceScope{ProjectId: call.Caller.ProjectId, SnapshotId: snapshot.commitID}, nil
}
