package repositoryAdapter

import (
	"context"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func repositoryObservation(ctx context.Context, call contracts.RepositoryEvidenceCall, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error)) contracts.RepositoryEvidenceResult {
	if strings.TrimSpace(call.Scope.ProjectId) == "" || strings.TrimSpace(call.Scope.SnapshotId) == "" {
		return repositoryGap(call.Scope, "requested repository scope is incomplete")
	}
	if call.UseCaseId == goModuleUseCase || call.GoPackageDirectory != nil {
		if err := validateGoModuleRequest(call); err != nil {
			return repositoryGap(call.Scope, err.Error())
		}
	}
	if observe == nil {
		return repositoryGap(call.Scope, "repository evidence provider is unavailable")
	}
	observed, err := observe(ctx, repositoryProviderCall(call))
	if err != nil {
		return repositoryGap(call.Scope, "repository evidence observation failed")
	}
	if observed.Scope != call.Scope {
		return repositoryGap(call.Scope, "repository evidence scope does not match the request")
	}
	if call.UseCaseId == goModuleUseCase {
		return scopedGoModuleResult(call, observed)
	}
	return scopedGraphObservation(call.Scope, observed)
}
