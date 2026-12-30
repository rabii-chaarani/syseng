package repositoryAdapter

import (
	"context"
	"errors"
	"slices"
	"strings"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const impactEvidenceUseCase = "UC12"

func validateImpactBaseScope(head, base contracts.EvidenceScope) error {
	if strings.TrimSpace(base.SnapshotId) == "" || base.ProjectId != head.ProjectId {
		return errors.New("UC12 completed comparison base scope is invalid")
	}
	return nil
}

func validateImpactRequest(call contracts.RepositoryEvidenceCall) error {
	if call.UseCaseId != impactEvidenceUseCase || !contracts.ImpactEvidenceEnabled() {
		return errors.New("UC12 change evidence unavailable")
	}
	if call.Exchange == nil || call.TraceSelection != nil || call.TraceLinks != nil || call.RelatedModel != nil || call.GoPackageDirectory != nil {
		return errors.New("UC12 change evidence request is incomplete or mixed")
	}
	switch request := call.Uc12.(type) {
	case contracts.ReadImpactSnapshot:
		return nil
	case contracts.CompareCompletedImpactChange:
		return validateImpactBaseScope(call.Scope, request.Base)
	default:
		return errors.New("unsupported UC12 request")
	}
}

func impactEvidenceObservation(ctx context.Context, call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult, graph GraphResolver) contracts.RepositoryEvidenceResult {
	if hasUnrelatedImpactEvidence(observed) {
		return impactEvidenceGap(call, "UC12 repository evidence reply mixes another operation")
	}
	observed = cloneImpactObservation(observed)
	switch request := call.Uc12.(type) {
	case contracts.ReadImpactSnapshot:
		return checkedImpactSnapshot(ctx, call, observed, graph)
	case contracts.CompareCompletedImpactChange:
		return checkedImpactComparison(ctx, call, request.Base, observed, graph)
	default:
		return impactEvidenceGap(call, "UC12 change evidence request type is unsupported")
	}
}

func checkedImpactSnapshot(ctx context.Context, call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult, graph GraphResolver) contracts.RepositoryEvidenceResult {
	if _, ok := observed.Uc12.(contracts.ImpactSnapshotObservation); !ok {
		return impactEvidenceGap(call, "UC12 snapshot reply type does not match the request")
	}
	if observed.Dependencies == nil {
		return impactEvidenceProviderGap(call, observed, "repository snapshot evidence unavailable")
	}
	if !matchesGeneration(ctx, call.Scope, observed.GraphGeneration, graph) {
		return impactEvidenceProviderGap(call, observed, "UC12 snapshot graph generation is not verified")
	}
	return observed
}

func checkedImpactComparison(ctx context.Context, call contracts.RepositoryEvidenceCall, base contracts.EvidenceScope, observed contracts.RepositoryEvidenceResult, graph GraphResolver) contracts.RepositoryEvidenceResult {
	c, ok := observed.Uc12.(contracts.CompletedImpactComparison)
	if !ok || c.Base != base || observed.Dependencies != nil {
		return impactEvidenceGap(call, "UC12 comparison reply does not match the request")
	}
	// Missing generations are legal only for a gap. A stale claim cannot
	// supply even a dispute about the independently verified snapshot.
	if (c.Delta != nil || observed.GraphGeneration != nil) && !matchesGeneration(ctx, call.Scope, observed.GraphGeneration, graph) {
		return impactEvidenceGap(call, "UC12 comparison head generation is not verified")
	}
	if (c.Delta != nil || c.BaseGraphGeneration != nil) && !matchesGeneration(ctx, base, c.BaseGraphGeneration, graph) {
		return impactEvidenceGap(call, "UC12 comparison base generation is not verified")
	}
	if call.Scope == base && conflictingSelfComparison(observed.GraphGeneration, c) {
		return impactEvidenceGap(call, "inconsistent comparison of the same immutable scope")
	}
	if c.Delta == nil && len(observed.Gaps) == 0 {
		observed.Gaps = []string{"UC12 completed comparison delta is unavailable"}
	}
	return observed
}

func conflictingSelfComparison(head *string, c contracts.CompletedImpactComparison) bool {
	return (head != nil && c.BaseGraphGeneration != nil && *head != *c.BaseGraphGeneration) || (c.Delta != nil && hasImpactChanges(c.Delta))
}

func hasImpactChanges(d *contracts.ObservedImpactDelta) bool {
	return len(d.IntroducedElements)+len(d.ModifiedElements)+len(d.RemovedElements)+len(d.IntroducedRelations)+len(d.RemovedRelations) > 0
}

func requestGap(call contracts.RepositoryEvidenceCall, reason string) contracts.RepositoryEvidenceResult {
	if call.UseCaseId == impactEvidenceUseCase && call.Uc12 != nil {
		return impactEvidenceGap(call, reason)
	}
	return repositoryCallGap(call, reason)
}

func hasUnrelatedImpactEvidence(observed contracts.RepositoryEvidenceResult) bool {
	return observed.MatchedModel != nil || observed.MatchedFeatureKey != nil || len(observed.Features) != 0 || len(observed.Links) != 0 ||
		observed.Change != nil || len(observed.EditTargets) != 0 || observed.Examination != nil || observed.TraceSelection != nil ||
		observed.TraceLinks != nil || observed.GoModule != nil
}

func cloneImpactObservation(observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	observed.Exchange = cloneEvidenceValue(observed.Exchange)
	observed.GraphGeneration = cloneEvidenceValue(observed.GraphGeneration)
	observed.Dependencies = cloneRepositoryEvidence(observed.Dependencies)
	observed.Gaps = slices.Clone(observed.Gaps)
	observed.Uc12 = cloneImpactReply(observed.Uc12)
	return observed
}

func matchesGeneration(ctx context.Context, scope contracts.EvidenceScope, expected *string, graph GraphResolver) bool {
	if graph == nil || expected == nil || *expected == "" || strings.TrimSpace(*expected) != *expected {
		return false
	}
	observed, generation, err := graph(ctx, scope)
	return err == nil && ctx.Err() == nil && observed == scope && generation == *expected
}

func impactEvidenceGap(call contracts.RepositoryEvidenceCall, reason string) contracts.RepositoryEvidenceResult {
	result := repositoryCallGap(call, reason)
	switch request := call.Uc12.(type) {
	case contracts.ReadImpactSnapshot:
		result.Uc12 = contracts.ImpactSnapshotObservation{}
	case contracts.CompareCompletedImpactChange:
		result.Uc12 = contracts.CompletedImpactComparison{Base: request.Base}

	}
	return result
}

func impactEvidenceProviderGap(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult, reason string) contracts.RepositoryEvidenceResult {
	result := impactEvidenceGap(call, reason)
	result.Gaps = append(result.Gaps, observed.Gaps...)
	return result
}
