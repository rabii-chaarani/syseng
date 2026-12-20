package repositoryAdapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func repositoryObservation(ctx context.Context, call contracts.RepositoryEvidenceCall, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error)) contracts.RepositoryEvidenceResult {
	if err := validateRepositoryRequest(call); err != nil {
		return repositoryCallGap(call, err.Error())
	}
	if observe == nil {
		return repositoryCallGap(call, "repository evidence provider is unavailable")
	}
	call = cloneRepositoryEvidenceCall(call)
	observed, err := observe(ctx, cloneRepositoryEvidenceCall(call))
	if err != nil {
		return repositoryCallGap(call, "repository evidence observation failed")
	}
	return scopedRepositoryResult(call, observed)
}
