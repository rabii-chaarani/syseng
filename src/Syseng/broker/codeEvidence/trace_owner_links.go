package codeevidence

import (
	"context"
	"errors"
	"reflect"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func collectTraceCorrespondences(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, binding brokercontracts.TraceEvidenceBinding, endpoint codecontracts.TraceEndpoint) (modelvalue.List[brokercontracts.RealisationEvidence], error) {
	links, available, err := requestRepositoryTraceLinks(ctx, port, dispatch, binding, endpoint)
	if err != nil || !available || links == nil {
		return nil, err
	}
	qualified := traceUniqueCandidates(links.Links, endpoint)
	if len(qualified) == 0 {
		return nil, nil
	}
	if binding.EndpointKind == brokercontracts.EndpointKindActionEndpoint {
		evidence := make(modelvalue.List[brokercontracts.RealisationEvidence], 0, len(qualified))
		for _, link := range qualified {
			evidence = append(evidence, brokercontracts.RealisationEvidence{
				FunctionId: link.FunctionId, ActionId: link.ActionId, EstablishedInScope: true,
			})
		}
		return evidence, nil
	}

	verified, available, err := requestTraceActionVerification(ctx, port, dispatch, binding, endpoint, qualified)
	if err != nil || !available {
		return nil, err
	}
	verifiedSet := make(map[string]struct{}, len(verified))
	for _, identity := range verified {
		verifiedSet[identity] = struct{}{}
	}
	evidence := make(modelvalue.List[brokercontracts.RealisationEvidence], 0, len(qualified))
	for _, link := range qualified {
		if _, established := verifiedSet[link.ActionId]; !established {
			continue
		}
		evidence = append(evidence, brokercontracts.RealisationEvidence{
			FunctionId: link.FunctionId, ActionId: link.ActionId, EstablishedInScope: true,
		})
	}
	return evidence, nil
}

func requestRepositoryTraceLinks(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, binding brokercontracts.TraceEvidenceBinding, endpoint codecontracts.TraceEndpoint) (*brokercontracts.TraceRepositoryLinkResult, bool, error) {
	if binding.Graph.Generation == nil || port.RepositoryRequest == nil || port.RepositoryEvidence == nil {
		return nil, false, nil
	}
	linkCall := brokercontracts.TraceRepositoryLinkCall{PinnedSelection: binding, EndpointId: endpoint.EndpointId}
	call := &brokercontracts.RepositoryEvidenceCall{Scope: binding.Repository, UseCaseId: "UC09", TraceLinks: &linkCall}
	if err := sendTraceValue(ctx, port.RepositoryRequest, call, "repository evidence request"); err != nil {
		return nil, false, err
	}
	result, open, err := receiveTraceRepositoryEvidence(ctx, port.RepositoryEvidence)
	if err != nil || !open {
		return nil, false, err
	}
	if err := validateRepositoryEvidenceExchange(dispatch.InvocationId, call.Exchange, result.Exchange); err != nil {
		return nil, false, err
	}
	if result.Scope != call.Scope || hasUnrelatedTraceRepositoryEvidence(result, false, true) {
		return nil, false, errors.New("UC09 repository link response does not match the bound request")
	}
	if len(result.Gaps) != 0 {
		if result.TraceLinks != nil || result.TraceSelection != nil || result.GraphGeneration != nil {
			return nil, false, errors.New("UC09 repository link response returned both a gap and trace evidence")
		}
		return nil, false, nil
	}
	if result.TraceLinks == nil || result.TraceSelection != nil || !reflect.DeepEqual(result.TraceLinks.ForEndpoint, linkCall) {
		return nil, false, errors.New("UC09 repository link response omitted or mismatched its typed receipt")
	}
	if result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == "" || *result.GraphGeneration != *binding.Graph.Generation {
		return nil, false, errors.New("UC09 repository links do not match the resolved graph generation")
	}
	return result.TraceLinks, true, nil
}

func requestTraceActionVerification(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, binding brokercontracts.TraceEvidenceBinding, endpoint codecontracts.TraceEndpoint, links []brokercontracts.TraceLinkCandidate) ([]string, bool, error) {
	if port.ModelRequest == nil || port.ModelEvidence == nil {
		return nil, false, nil
	}
	proposed := make([]string, 0, len(links))
	for _, link := range links {
		proposed = append(proposed, link.ActionId)
	}
	proposed = uniqueStrings(proposed)
	endpointCall := brokercontracts.TraceRepositoryLinkCall{PinnedSelection: binding, EndpointId: endpoint.EndpointId}
	actions := brokercontracts.TraceActionVerificationCall{ForEndpoint: endpointCall, ProposedActionIds: proposed}
	call := &brokercontracts.ModelEvidenceCall{
		Scope:        binding.Model.Scope,
		ModelEntry:   binding.Model.ModelEntry,
		Operation:    brokercontracts.ModelEvidenceOperationVerifyTraceActions,
		TraceActions: &actions,
	}
	if err := sendTraceValue(ctx, port.ModelRequest, call, "model evidence request"); err != nil {
		return nil, false, err
	}
	result, open, err := receiveTraceModelEvidence(ctx, port.ModelEvidence)
	if err != nil || !open {
		return nil, false, err
	}
	if err := validateModelEvidenceExchange(dispatch.InvocationId, call, result); err != nil {
		return nil, false, err
	}
	if err := validateModelTraceEnvelope(result, false, true); err != nil {
		return nil, false, err
	}
	if result.Blocker != nil {
		return nil, false, nil
	}
	if result.TraceActions == nil || !reflect.DeepEqual(result.TraceActions.ForActions, actions) {
		return nil, false, errors.New("UC09 model action verification does not match the proposed actions")
	}
	verified, err := verifiedTraceActionSet(proposed, result.TraceActions.VerifiedActionIds)
	if err != nil {
		return nil, false, err
	}
	return verified, true, nil
}
