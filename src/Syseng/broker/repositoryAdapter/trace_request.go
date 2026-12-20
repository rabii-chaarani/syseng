package repositoryAdapter

import (
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const traceUseCase = "UC09"

func validateTraceRequest(call contracts.RepositoryEvidenceCall) error {
	if call.RelatedModel != nil || len(call.Selection) != 0 {
		return errors.New("UC09 requires only the pinned trace selection")
	}
	if call.Exchange == nil {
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

	return validateTraceLinks(call.Scope, call.TraceLinks)
}

func validateTraceLinks(scope contracts.EvidenceScope, request *contracts.TraceRepositoryLinkCall) error {
	if strings.TrimSpace(request.EndpointId) == "" {
		return errors.New("UC09 repository link endpoint is incomplete")
	}
	if request.PinnedSelection.EndpointKind != contracts.EndpointKindFunctionEndpoint && request.PinnedSelection.EndpointKind != contracts.EndpointKindActionEndpoint {
		return errors.New("UC09 repository link endpoint kind is invalid")
	}
	if err := validateTraceBinding(scope, request.PinnedSelection); err != nil {
		return err
	}
	if request.PinnedSelection.Graph.Generation == nil {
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
