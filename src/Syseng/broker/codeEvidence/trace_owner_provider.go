package codeevidence

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func resolveTraceEndpoints(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, binding brokercontracts.TraceEvidenceBinding) ([]codecontracts.TraceEndpoint, error) {
	var lookup *brokercontracts.TraceEndpointLookupResult
	var available bool
	var err error
	switch binding.EndpointKind {
	case brokercontracts.EndpointKindActionEndpoint:
		lookup, available, err = requestModelTraceSelection(ctx, port, dispatch, binding)
	case brokercontracts.EndpointKindFunctionEndpoint:
		lookup, available, err = requestRepositoryTraceSelection(ctx, port, dispatch, binding)
	default:
		return nil, errors.New("UC09 trace endpoint kind is invalid")
	}
	if err != nil || !available || lookup == nil {
		return nil, err
	}
	return traceEndpointsFromLookup(binding, lookup, binding.EndpointKind == brokercontracts.EndpointKindFunctionEndpoint && binding.Graph.Generation == nil)
}

func requestModelTraceSelection(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, binding brokercontracts.TraceEvidenceBinding) (*brokercontracts.TraceEndpointLookupResult, bool, error) {
	if port.ModelRequest == nil || port.ModelEvidence == nil {
		return nil, false, nil
	}
	call := &brokercontracts.ModelEvidenceCall{
		Scope:          binding.Model.Scope,
		ModelEntry:     binding.Model.ModelEntry,
		Operation:      brokercontracts.ModelEvidenceOperationResolveTraceAction,
		TraceSelection: &binding,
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
	if err := validateModelTraceEnvelope(result, true, false); err != nil {
		return nil, false, err
	}
	if result.Blocker != nil {
		return nil, false, nil
	}
	if result.TraceSelection == nil || !reflect.DeepEqual(result.TraceSelection.PinnedSelection, binding) {
		return nil, false, errors.New("UC09 model action lookup does not match the bound selection")
	}
	return result.TraceSelection, true, nil
}

func requestRepositoryTraceSelection(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, binding brokercontracts.TraceEvidenceBinding) (*brokercontracts.TraceEndpointLookupResult, bool, error) {
	if port.RepositoryRequest == nil || port.RepositoryEvidence == nil {
		return nil, false, nil
	}
	call := &brokercontracts.RepositoryEvidenceCall{Scope: binding.Repository, UseCaseId: "UC09", TraceSelection: &binding}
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
	if result.Scope != call.Scope || hasUnrelatedTraceRepositoryEvidence(result, true, false) {
		return nil, false, errors.New("UC09 repository lookup response does not match the bound request")
	}
	if len(result.Gaps) != 0 {
		if result.TraceSelection != nil || result.TraceLinks != nil || result.GraphGeneration != nil {
			return nil, false, errors.New("UC09 repository lookup returned both a gap and trace evidence")
		}
		return nil, false, nil
	}
	if result.TraceSelection == nil || result.TraceLinks != nil || !reflect.DeepEqual(result.TraceSelection.PinnedSelection, binding) {
		return nil, false, errors.New("UC09 repository lookup omitted or mismatched its typed receipt")
	}
	if binding.Graph.Generation == nil {
		if result.GraphGeneration != nil || result.TraceSelection.Complete || len(result.TraceSelection.EstablishedEndpointIds) != 0 ||
			result.TraceSelection.UniqueEndpointId != nil || result.TraceSelection.OutsideScope != nil {
			return nil, false, errors.New("UC09 unavailable graph lookup contains established endpoint evidence")
		}
	} else if result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == "" || *result.GraphGeneration != *binding.Graph.Generation {
		return nil, false, errors.New("UC09 repository lookup generation does not match the resolved graph")
	}
	return result.TraceSelection, true, nil
}

func traceEndpointsFromLookup(binding brokercontracts.TraceEvidenceBinding, lookup *brokercontracts.TraceEndpointLookupResult, unavailableGraph bool) ([]codecontracts.TraceEndpoint, error) {
	if lookup == nil || !reflect.DeepEqual(lookup.PinnedSelection, binding) {
		return nil, errors.New("UC09 endpoint lookup is not pinned to the admitted selection")
	}
	identities := make([]string, 0, len(lookup.EstablishedEndpointIds))
	seen := make(map[string]struct{}, len(lookup.EstablishedEndpointIds))
	for _, identity := range lookup.EstablishedEndpointIds {
		if strings.TrimSpace(identity) == "" {
			return nil, errors.New("UC09 endpoint lookup contains an empty identity")
		}
		if _, duplicate := seen[identity]; duplicate {
			continue
		}
		seen[identity] = struct{}{}
		identities = append(identities, identity)
	}
	if unavailableGraph && (lookup.Complete || len(identities) != 0 || lookup.UniqueEndpointId != nil || lookup.OutsideScope != nil) {
		return nil, errors.New("UC09 unavailable graph lookup contains established endpoint evidence")
	}
	if lookup.UniqueEndpointId != nil && (strings.TrimSpace(*lookup.UniqueEndpointId) == "" || len(identities) != 1 || identities[0] != *lookup.UniqueEndpointId) {
		return nil, errors.New("UC09 endpoint uniqueness proof conflicts with established identities")
	}
	unique := len(identities) == 1 && (lookup.Complete || lookup.UniqueEndpointId != nil)
	if lookup.OutsideScope != nil {
		if !unique || lookup.OutsideScope.EndpointId != identities[0] || strings.TrimSpace(lookup.OutsideScope.ScopeEvidenceId) == "" {
			return nil, errors.New("UC09 outside-scope proof does not identify the unique endpoint")
		}
	}
	if unique {
		endpoint := codecontracts.TraceEndpoint{
			SelectionKey: binding.SelectionKey,
			EndpointId:   identities[0],
			EndpointKind: binding.EndpointKind,
			KnownOutside: lookup.OutsideScope != nil,
		}
		return []codecontracts.TraceEndpoint{endpoint}, nil
	}
	if lookup.Complete && len(identities) > 1 {
		endpoints := make([]codecontracts.TraceEndpoint, 0, len(identities))
		for _, identity := range identities {
			endpoints = append(endpoints, codecontracts.TraceEndpoint{
				SelectionKey: binding.SelectionKey,
				EndpointId:   identity,
				EndpointKind: binding.EndpointKind,
			})
		}
		return endpoints, nil
	}
	return nil, nil
}

func validateModelEvidenceExchange(invocationID string, call *brokercontracts.ModelEvidenceCall, result *brokercontracts.ModelEvidenceResult) error {
	if result == nil {
		return errors.New("UC09 model evidence provider returned no result")
	}
	if call == nil || call.Exchange == nil || result.Exchange == nil || call.Exchange.InvocationId != invocationID ||
		strings.TrimSpace(call.Exchange.RequestId) == "" || *call.Exchange != *result.Exchange {
		return errors.New("UC09 model evidence exchange does not match the gateway assignment")
	}
	if result.Scope != call.Scope {
		return errors.New("UC09 model evidence scope does not match the bound selection")
	}
	return nil
}

func validateModelTraceEnvelope(result *brokercontracts.ModelEvidenceResult, allowSelection, allowActions bool) error {
	if result.Blocker != nil && (result.TraceSelection != nil || result.TraceActions != nil) {
		return errors.New("UC09 model evidence returned both a blocker and trace evidence")
	}
	if result.PlanningRead != nil || result.RegisteredDraftValidation != nil || result.DraftFingerprint != nil ||
		result.AffectedDraft != nil || result.ScenarioClosure != nil || result.Resolved != nil || result.SubmittedModel != nil ||
		len(result.Features) != 0 || result.FeatureLookupComplete != nil || result.DesignReview != nil ||
		result.SourceGeneration != nil || result.SourceGenerationReadFailure != nil || result.Diagnostics != nil ||
		result.ScenarioPreparation != nil || result.ScenarioExecutionStatus != "" || result.Observations != nil ||
		result.EarlySimulationStart != nil || result.EarlySimulationTerminal != nil ||
		(!allowSelection && result.TraceSelection != nil) || (!allowActions && result.TraceActions != nil) {
		return errors.New("UC09 model evidence contains an unrelated response variant")
	}
	return nil
}

func validateRepositoryEvidenceExchange(invocationID string, request, response *brokercontracts.EvidenceExchange) error {
	if request == nil || response == nil || request.InvocationId != invocationID || strings.TrimSpace(request.RequestId) == "" || *request != *response {
		return errors.New("UC09 repository evidence exchange does not match the gateway assignment")
	}
	return nil
}

func hasUnrelatedTraceRepositoryEvidence(result *brokercontracts.RepositoryEvidenceResult, allowSelection, allowLinks bool) bool {
	return result == nil || result.MatchedModel != nil || result.MatchedFeatureKey != nil || len(result.Features) != 0 ||
		len(result.Links) != 0 || result.Change != nil || result.Dependencies != nil || len(result.EditTargets) != 0 ||
		result.Examination != nil || result.GoModule != nil || (!allowSelection && result.TraceSelection != nil) || (!allowLinks && result.TraceLinks != nil)
}

func receiveTraceModelEvidence(ctx context.Context, channel <-chan *brokercontracts.ModelEvidenceResult) (*brokercontracts.ModelEvidenceResult, bool, error) {
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	case result, ok := <-channel:
		if !ok {
			return nil, false, errors.New("UC09 model evidence channel is closed")
		}
		return result, true, nil
	}
}

func receiveTraceRepositoryEvidence(ctx context.Context, channel <-chan *brokercontracts.RepositoryEvidenceResult) (*brokercontracts.RepositoryEvidenceResult, bool, error) {
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	case result, ok := <-channel:
		if !ok {
			return nil, false, errors.New("UC09 repository evidence channel is closed")
		}
		return result, true, nil
	}
}

func sendTraceValue[T any](ctx context.Context, channel chan<- T, value T, name string) (err error) {
	if channel == nil {
		return fmt.Errorf("UC09 %s lane is unavailable", name)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = fmt.Errorf("UC09 %s lane is closed", name)
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case channel <- value:
		return nil
	}
}

func traceUniqueCandidates(links []brokercontracts.TraceLinkCandidate, endpoint codecontracts.TraceEndpoint) []brokercontracts.TraceLinkCandidate {
	qualified := make([]brokercontracts.TraceLinkCandidate, 0, len(links))
	seen := make(map[string]struct{}, len(links))
	for _, link := range links {
		if strings.TrimSpace(link.FunctionId) == "" || strings.TrimSpace(link.ActionId) == "" ||
			(endpoint.EndpointKind == brokercontracts.EndpointKindFunctionEndpoint && link.FunctionId != endpoint.EndpointId) ||
			(endpoint.EndpointKind == brokercontracts.EndpointKindActionEndpoint && link.ActionId != endpoint.EndpointId) {
			continue
		}
		key := link.FunctionId + "\x00" + link.ActionId
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		qualified = append(qualified, link)
	}
	return qualified
}

func verifiedTraceActionSet(requested, verified []string) ([]string, error) {
	requestedSet := make(map[string]struct{}, len(requested))
	for _, identity := range requested {
		if strings.TrimSpace(identity) == "" {
			return nil, errors.New("UC09 proposed action identity is empty")
		}
		requestedSet[identity] = struct{}{}
	}
	result := make([]string, 0, len(verified))
	seen := make(map[string]struct{}, len(verified))
	for _, identity := range verified {
		if strings.TrimSpace(identity) == "" {
			return nil, errors.New("UC09 model action verification returned an empty identity")
		}
		if _, proposed := requestedSet[identity]; !proposed {
			return nil, errors.New("UC09 model action verification returned an unrequested identity")
		}
		if _, duplicate := seen[identity]; duplicate {
			continue
		}
		seen[identity] = struct{}{}
		result = append(result, identity)
	}
	return result, nil
}

func uniqueStrings(values []string) []string {
	unique := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, duplicate := seen[value]; duplicate {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}
