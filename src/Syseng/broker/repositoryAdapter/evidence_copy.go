package repositoryAdapter

import (
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func cloneEvidenceValue[T any](value *T) *T {
	if value == nil {
		return nil
	}
	return new(*value)
}

func cloneTraceEvidenceBinding(binding contracts.TraceEvidenceBinding) contracts.TraceEvidenceBinding {
	binding.Graph.Generation = cloneEvidenceValue(binding.Graph.Generation)
	binding.Graph.Unavailable = cloneEvidenceValue(binding.Graph.Unavailable)
	return binding
}

func cloneRepositoryEvidenceCall(call contracts.RepositoryEvidenceCall) contracts.RepositoryEvidenceCall {
	call.Exchange = cloneEvidenceValue(call.Exchange)
	call.Selection = slices.Clone(call.Selection)
	call.Uc12 = cloneImpactRequest(call.Uc12)
	call.RelatedModel = cloneEvidenceValue(call.RelatedModel)
	call.GoPackageDirectory = cloneEvidenceValue(call.GoPackageDirectory)
	if call.TraceSelection != nil {
		binding := cloneTraceEvidenceBinding(*call.TraceSelection)
		call.TraceSelection = &binding
	}
	if call.TraceLinks != nil {
		links := *call.TraceLinks
		links.PinnedSelection = cloneTraceEvidenceBinding(links.PinnedSelection)
		call.TraceLinks = &links
	}
	return call
}

func cloneImpactRequest(request contracts.ImpactRepositoryRequest) contracts.ImpactRepositoryRequest {
	switch value := request.(type) {
	case contracts.ReadImpactSnapshot:
		return value
	case *contracts.ReadImpactSnapshot:
		if value != nil {
			return *value
		}
	case contracts.CompareCompletedImpactChange:
		return value
	case *contracts.CompareCompletedImpactChange:
		if value != nil {
			return *value
		}
	}
	return request
}

func cloneImpactReply(reply contracts.ImpactRepositoryReply) contracts.ImpactRepositoryReply {
	switch value := reply.(type) {
	case contracts.ImpactSnapshotObservation:
		return value
	case *contracts.ImpactSnapshotObservation:
		if value != nil {
			return *value
		}
	case contracts.CompletedImpactComparison:
		return cloneCompletedImpactComparison(value)
	case *contracts.CompletedImpactComparison:
		if value != nil {
			return cloneCompletedImpactComparison(*value)
		}
	}
	return reply
}

func cloneCompletedImpactComparison(comparison contracts.CompletedImpactComparison) contracts.CompletedImpactComparison {
	comparison.BaseGraphGeneration = cloneEvidenceValue(comparison.BaseGraphGeneration)
	comparison.Delta = cloneObservedImpactDelta(comparison.Delta)
	comparison.DisputedRelations = slices.Clone(comparison.DisputedRelations)
	return comparison
}

func cloneObservedImpactDelta(delta *contracts.ObservedImpactDelta) *contracts.ObservedImpactDelta {
	if delta == nil {
		return nil
	}
	clone := *delta
	clone.IntroducedElements = slices.Clone(delta.IntroducedElements)
	clone.ModifiedElements = slices.Clone(delta.ModifiedElements)
	clone.RemovedElements = slices.Clone(delta.RemovedElements)
	clone.IntroducedRelations = cloneImpactRelations(delta.IntroducedRelations)
	clone.RemovedRelations = cloneImpactRelations(delta.RemovedRelations)
	return &clone
}

func cloneImpactRelations(relations []contracts.ImpactRelation) []contracts.ImpactRelation {
	clone := slices.Clone(relations)
	for index := range clone {
		clone[index].Affected = cloneEvidenceValue(clone[index].Affected)
	}
	return clone
}

func cloneRepositoryEvidence(evidence *contracts.RepositoryEvidence) *contracts.RepositoryEvidence {
	if evidence == nil {
		return nil
	}
	clone := *evidence
	clone.Elements = slices.Clone(evidence.Elements)
	clone.Relations = cloneImpactRelations(evidence.Relations)
	return &clone
}

func cloneTraceObservation(observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	observed.GraphGeneration = cloneEvidenceValue(observed.GraphGeneration)
	if observed.TraceSelection != nil {
		lookup := *observed.TraceSelection
		lookup.PinnedSelection = cloneTraceEvidenceBinding(lookup.PinnedSelection)
		lookup.EstablishedEndpointIds = slices.Clone(lookup.EstablishedEndpointIds)
		lookup.UniqueEndpointId = cloneEvidenceValue(lookup.UniqueEndpointId)
		lookup.OutsideScope = cloneEvidenceValue(lookup.OutsideScope)
		observed.TraceSelection = &lookup
	}
	if observed.TraceLinks != nil {
		links := *observed.TraceLinks
		links.ForEndpoint.PinnedSelection = cloneTraceEvidenceBinding(links.ForEndpoint.PinnedSelection)
		links.Links = slices.Clone(links.Links)
		observed.TraceLinks = &links
	}
	return observed
}
