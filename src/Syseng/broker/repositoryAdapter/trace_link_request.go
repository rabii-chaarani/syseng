package repositoryAdapter

import (
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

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
