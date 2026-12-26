package repositoryAdapter

import "context"
import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func scopedRepositoryResult(ctx context.Context, call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult, graph GraphResolver) contracts.RepositoryEvidenceResult {
	if observed.Scope != call.Scope {
		return requestGap(call, "repository evidence scope does not match the request")
	}
	if !sameEvidenceExchange(call.Exchange, observed.Exchange) {
		return requestGap(call, "repository evidence exchange does not match the request")
	}
	if call.Uc12 != nil {
		return impactEvidenceObservation(ctx, call, observed, graph)
	}
	if observed.Uc12 != nil {
		return requestGap(call, "unexpected UC12 change evidence")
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
