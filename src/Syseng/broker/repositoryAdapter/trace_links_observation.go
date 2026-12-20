package repositoryAdapter

import (
	"reflect"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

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
