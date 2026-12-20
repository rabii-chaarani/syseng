package repositoryAdapter

import (
	"reflect"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func scopedTraceObservation(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	var binding contracts.TraceEvidenceBinding
	if call.TraceSelection != nil {
		binding = *call.TraceSelection
	} else {
		binding = call.TraceLinks.PinnedSelection
	}
	generation, unavailable, err := traceGraphPin(binding)
	if err != nil {
		return repositoryCallGap(call, err.Error())
	}

	if hasUnrelatedTraceEvidence(call, observed) {
		return repositoryCallGap(call, "UC09 repository evidence contains an unrelated response variant")
	}
	if unavailable {
		if observed.GraphGeneration != nil {
			return repositoryCallGap(call, "UC09 repository evidence returned a graph generation for an unavailable graph")
		}
	} else if observed.GraphGeneration == nil || strings.TrimSpace(*observed.GraphGeneration) == "" || *observed.GraphGeneration != generation {
		return repositoryCallGap(call, "UC09 repository evidence graph generation does not match the resolved pin")
	}

	if call.TraceSelection != nil {
		return scopedTraceLookup(call, observed, unavailable)
	}
	return scopedTraceLinks(call, observed)
}

func scopedTraceLookup(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult, unavailable bool) contracts.RepositoryEvidenceResult {
	lookup := observed.TraceSelection
	if lookup == nil || !reflect.DeepEqual(lookup.PinnedSelection, *call.TraceSelection) {
		return repositoryCallGap(call, "UC09 repository lookup does not match the requested selection")
	}
	if !validTraceProof(lookup) {
		return repositoryCallGap(call, "UC09 endpoint proof does not match the observed identities")
	}
	if unavailable && (lookup.Complete || len(lookup.EstablishedEndpointIds) != 0 || lookup.UniqueEndpointId != nil || lookup.OutsideScope != nil) {
		return repositoryCallGap(call, "UC09 unavailable graph lookup contains unestablished endpoint evidence")
	}
	return cloneTraceObservation(observed)
}

func scopedTraceLinks(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	binding := call.TraceLinks.PinnedSelection
	links := observed.TraceLinks
	if links == nil || !reflect.DeepEqual(links.ForEndpoint, *call.TraceLinks) {
		return repositoryCallGap(call, "UC09 repository links do not match the requested endpoint")
	}
	for _, link := range links.Links {
		if strings.TrimSpace(link.FunctionId) == "" || strings.TrimSpace(link.ActionId) == "" ||
			(binding.EndpointKind == contracts.EndpointKindFunctionEndpoint && link.FunctionId != call.TraceLinks.EndpointId) ||
			(binding.EndpointKind == contracts.EndpointKindActionEndpoint && link.ActionId != call.TraceLinks.EndpointId) {
			return repositoryCallGap(call, "UC09 repository link does not correspond to the requested endpoint")
		}
	}
	return cloneTraceObservation(observed)
}

func hasUnrelatedTraceEvidence(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) bool {
	return observed.MatchedModel != nil || observed.MatchedFeatureKey != nil || len(observed.Features) != 0 ||
		len(observed.Links) != 0 || observed.Change != nil || observed.Dependencies != nil ||
		len(observed.EditTargets) != 0 || observed.Examination != nil || observed.GoModule != nil || len(observed.Gaps) != 0 ||
		(call.TraceSelection != nil && observed.TraceLinks != nil) || (call.TraceLinks != nil && observed.TraceSelection != nil)
}
