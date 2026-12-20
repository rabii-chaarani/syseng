package repositoryAdapter

import (
	"context"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func resolvedSelectionBlocker(ctx context.Context, call *contracts.RepositorySelectionResolutionCall, scope contracts.EvidenceScope, err error) string {
	if ctx.Err() != nil {
		return "repository selection was cancelled"
	}
	if err != nil {
		return "repository selection could not be resolved"
	}
	if scope.ProjectId != call.Caller.ProjectId {
		return "repository selection resolved outside the caller's project"
	}
	if strings.TrimSpace(scope.SnapshotId) == "" {
		return "repository selection resolved without an immutable snapshot ID"
	}
	return ""
}
