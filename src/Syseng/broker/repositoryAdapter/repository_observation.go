package repositoryAdapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func repositoryObservation(ctx context.Context, call contracts.RepositoryEvidenceCall, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error), graph GraphResolver) contracts.RepositoryEvidenceResult {
	call = cloneRepositoryEvidenceCall(call)
	if err := validateRepositoryRequest(call); err != nil {
		return requestGap(call, err.Error())
	}
	if observe == nil {
		return observationUnavailable(call, "repository evidence provider is unavailable")
	}
	observed, err := observe(ctx, cloneRepositoryEvidenceCall(call))
	if err != nil || ctx.Err() != nil {
		return observationUnavailable(call, "repository evidence observation failed")
	}
	return scopedRepositoryResult(ctx, call, observed, graph)
}

// A resolved endpoint still has an identity during a link observer
// outage. Supply no counterparts. Invalid observations never take this path.
func observationUnavailable(call contracts.RepositoryEvidenceCall, reason string) contracts.RepositoryEvidenceResult {
	if call.UseCaseId == "UC09" && call.TraceLinks != nil {
		return contracts.RepositoryEvidenceResult{Scope: call.Scope, Exchange: cloneEvidenceValue(call.Exchange), GraphGeneration: cloneEvidenceValue(call.TraceLinks.PinnedSelection.Graph.Generation), TraceLinks: &contracts.TraceRepositoryLinkResult{ForEndpoint: *cloneEvidenceValue(call.TraceLinks)}}
	}
	return requestGap(call, reason)
}
