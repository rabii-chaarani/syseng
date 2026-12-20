package repositoryAdapter

import (
	"errors"
	"reflect"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const traceUseCase = "UC09"

func validateTraceRequest(call contracts.RepositoryEvidenceCall) error {
	if call.RelatedModel != nil || len(call.Selection) != 0 {
		return errors.New("UC09 requires only the pinned trace selection")
	}
	if call.Exchange == nil || strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return errors.New("UC09 repository evidence exchange is incomplete")
	}
	if (call.TraceSelection == nil) == (call.TraceLinks == nil) {
		return errors.New("UC09 repository evidence requires exactly one trace operation")
	}
	if call.TraceSelection != nil {
		if call.TraceSelection.EndpointKind != contracts.EndpointKindFunctionEndpoint {
			return errors.New("UC09 repository selection must identify a function endpoint")
		}
		return validateTraceBinding(call.Scope, *call.TraceSelection)
	}

	request := call.TraceLinks
	if strings.TrimSpace(request.EndpointId) == "" {
		return errors.New("UC09 repository link endpoint is incomplete")
	}
	if request.PinnedSelection.EndpointKind != contracts.EndpointKindFunctionEndpoint && request.PinnedSelection.EndpointKind != contracts.EndpointKindActionEndpoint {
		return errors.New("UC09 repository link endpoint kind is invalid")
	}
	if err := validateTraceBinding(call.Scope, request.PinnedSelection); err != nil {
		return err
	}
	_, unavailable, err := traceGraphPin(request.PinnedSelection)
	if err != nil {
		return err
	}
	if unavailable {
		return errors.New("UC09 repository links cannot be requested for an unavailable graph")
	}
	return nil
}

func validateTraceBinding(scope contracts.EvidenceScope, binding contracts.TraceEvidenceBinding) error {
	if strings.TrimSpace(binding.SelectionKey) == "" {
		return errors.New("UC09 repository selection is incomplete")
	}
	if binding.Repository != scope {
		return errors.New("UC09 trace binding repository scope does not match the request")
	}
	if strings.TrimSpace(binding.Model.Scope.ProjectId) == "" || strings.TrimSpace(binding.Model.Scope.SnapshotId) == "" || strings.TrimSpace(binding.Model.ModelEntry) == "" {
		return errors.New("UC09 trace binding model selection is incomplete")
	}
	if binding.Model.Scope.ProjectId != scope.ProjectId {
		return errors.New("UC09 trace model selection belongs to another project")
	}
	if _, _, err := traceGraphPin(binding); err != nil {
		return err
	}
	return nil
}

func traceGraphPin(binding contracts.TraceEvidenceBinding) (string, bool, error) {
	if binding.Graph.Generation != nil {
		if strings.TrimSpace(*binding.Graph.Generation) == "" || (binding.Graph.Unavailable != nil && *binding.Graph.Unavailable) {
			return "", false, errors.New("UC09 trace graph pin is invalid")
		}
		return *binding.Graph.Generation, false, nil
	}
	if binding.Graph.Unavailable != nil && *binding.Graph.Unavailable {
		return "", true, nil
	}
	return "", false, errors.New("UC09 trace graph pin is unavailable")
}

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

func cloneTraceObservation(observed contracts.RepositoryEvidenceResult) contracts.RepositoryEvidenceResult {
	observed.Exchange = cloneEvidenceExchange(observed.Exchange)
	observed.GraphGeneration = cloneEvidenceString(observed.GraphGeneration)
	if observed.TraceSelection != nil {
		lookup := *observed.TraceSelection
		lookup.PinnedSelection = cloneTraceEvidenceBinding(lookup.PinnedSelection)
		lookup.EstablishedEndpointIds = append(modelvalue.List[string](nil), lookup.EstablishedEndpointIds...)
		lookup.UniqueEndpointId = cloneEvidenceString(lookup.UniqueEndpointId)
		if lookup.OutsideScope != nil {
			outsideScope := *lookup.OutsideScope
			lookup.OutsideScope = &outsideScope
		}
		observed.TraceSelection = &lookup
	}
	if observed.TraceLinks != nil {
		links := *observed.TraceLinks
		links.ForEndpoint.PinnedSelection = cloneTraceEvidenceBinding(links.ForEndpoint.PinnedSelection)
		links.Links = append(modelvalue.List[contracts.TraceLinkCandidate](nil), links.Links...)
		observed.TraceLinks = &links
	}
	return observed
}

func hasUnrelatedTraceEvidence(call contracts.RepositoryEvidenceCall, observed contracts.RepositoryEvidenceResult) bool {
	return observed.MatchedModel != nil || observed.MatchedFeatureKey != nil || len(observed.Features) != 0 ||
		len(observed.Links) != 0 || observed.Change != nil || observed.Dependencies != nil ||
		len(observed.EditTargets) != 0 || observed.Examination != nil || observed.GoModule != nil || len(observed.Gaps) != 0 ||
		(call.TraceSelection != nil && observed.TraceLinks != nil) || (call.TraceLinks != nil && observed.TraceSelection != nil)
}
