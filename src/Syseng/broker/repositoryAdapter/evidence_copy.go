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
