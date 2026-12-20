package repositoryAdapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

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

func sameEvidenceExchange(requested, observed *contracts.EvidenceExchange) bool {
	if requested == nil || observed == nil {
		return requested == nil && observed == nil
	}
	return *requested == *observed
}
