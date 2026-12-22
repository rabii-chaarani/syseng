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
		return observationUnavailable(call, "repository evidence provider is unavailable")
	}
	call = cloneRepositoryEvidenceCall(call)
	observed, err := observe(ctx, cloneRepositoryEvidenceCall(call))
	if err != nil {
		return observationUnavailable(call, "repository evidence observation failed")
	}
	return scopedRepositoryResult(call, observed)
}

// A resolved model action still has an identity during a link observer
// outage. Supply no counterparts. Invalid observations never take this path.
func observationUnavailable(call contracts.RepositoryEvidenceCall, reason string) contracts.RepositoryEvidenceResult {
	if call.UseCaseId == "UC09" && call.TraceLinks != nil && call.TraceLinks.PinnedSelection.EndpointKind == contracts.EndpointKindActionEndpoint {
		return contracts.RepositoryEvidenceResult{Scope: call.Scope, Exchange: cloneEvidenceValue(call.Exchange), GraphGeneration: cloneEvidenceValue(call.TraceLinks.PinnedSelection.Graph.Generation), TraceLinks: &contracts.TraceRepositoryLinkResult{ForEndpoint: *cloneEvidenceValue(call.TraceLinks)}}
	}
	return repositoryCallGap(call, reason)
}
