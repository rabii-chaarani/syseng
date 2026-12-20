package repositoryAdapter

import (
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
