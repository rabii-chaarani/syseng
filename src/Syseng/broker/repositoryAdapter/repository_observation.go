package repositoryAdapter

import (
	"context"
	"errors"
	"strings"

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

func scopedRepositoryResult(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	if observed.Scope != call.Scope {
		return repositoryCallGap(call, "repository evidence scope does not match the request")
	}
	if !sameEvidenceExchange(call.Exchange, observed.Exchange) {
		return repositoryCallGap(call, "repository evidence exchange does not match the request")
	}
	observed.Exchange = cloneEvidenceValue(call.Exchange)
	if call.UseCaseId == goModuleUseCase {
		return scopedGoModuleResult(call, observed)
	}
	if call.UseCaseId == traceUseCase {
		return scopedTraceObservation(call, observed)
	}
	return scopedGraphObservation(call, observed)
}

func validateRepositoryRequest(call contracts.RepositoryEvidenceCall) error {
	if strings.TrimSpace(call.Scope.ProjectId) == "" || strings.TrimSpace(call.Scope.SnapshotId) == "" {
		return errors.New("requested repository scope is incomplete")
	}
	if call.Exchange != nil && (strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "") {
		return errors.New("repository evidence exchange is incomplete")
	}
	if call.UseCaseId == goModuleUseCase || call.GoPackageDirectory != nil {
		return validateGoModuleRequest(call)
	}
	if call.UseCaseId == traceUseCase {
		return validateTraceRequest(call)
	}
	if call.TraceSelection != nil || call.TraceLinks != nil {
		return errors.New("trace evidence requires UC09")
	}
	if call.UseCaseId == investigationUseCase && !validFeatureBinding(call) {
		return errors.New("incomplete investigation binding")
	}
	return nil
}

func sameEvidenceExchange(requested, observed *contracts.EvidenceExchange) bool {
	if requested == nil || observed == nil {
		return requested == nil && observed == nil
	}
	return *requested == *observed
}

func repositoryCallGap(call contracts.RepositoryEvidenceCall, reason string) contracts.RepositoryEvidenceResult {
	result := repositoryGap(call.Scope, reason)
	result.Exchange = cloneEvidenceValue(call.Exchange)
	return result
}
