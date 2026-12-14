package codeevidence

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// Run handles UC06 investigation calls delivered through the broker's controlled workflow port.
func Run(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	if ctx == nil {
		return errors.New("UC06 owner requires a context")
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case dispatch, ok := <-port.Dispatch:
			if err := ctx.Err(); err != nil {
				return err
			}
			if !ok {
				return nil
			}
			if err := handleInvestigation(ctx, port, dispatch); err != nil {
				return fmt.Errorf("UC06 invocation %q: %w", dispatch.InvocationId, err)
			}
		}
	}
}

func handleInvestigation(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch) error {
	request, ok := dispatch.Request.(contracts.InvestigateFeature)
	if !ok {
		return fmt.Errorf("unsupported workflow request %T", dispatch.Request)
	}
	if strings.TrimSpace(dispatch.InvocationId) == "" || dispatch.Caller.Role != contracts.CallerRoleEngineer || strings.TrimSpace(dispatch.Caller.PrincipalId) == "" || strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return errors.New("investigation requires an authenticated engineer caller")
	}

	features := modelvalue.List[brokercontracts.FeatureEvidence](nil)
	if request.Selection != nil {
		bound := dispatch.ModelEvidenceSelection
		if bound == nil || strings.TrimSpace(request.Model.SnapshotKey) == "" || strings.TrimSpace(request.Model.ModelEntry) == "" ||
			strings.TrimSpace(bound.Scope.ProjectId) == "" || strings.TrimSpace(bound.Scope.SnapshotId) == "" || strings.TrimSpace(bound.ModelEntry) == "" ||
			bound.Scope.ProjectId != dispatch.Caller.ProjectId {
			return errors.New("investigation model selection is not bound to the request and caller")
		}
		modelResult, err := inspectFeatures(ctx, port, dispatch, request, *bound)
		if err != nil {
			return err
		}
		for _, feature := range modelResult.Features {
			if feature.SelectionKey != *request.Selection {
				continue
			}
			feature.Functions = nil
			feature.Gaps = slices.Clone(feature.Gaps)
			features = append(features, feature)
		}
		complete := modelResult.FeatureLookupComplete != nil && *modelResult.FeatureLookupComplete
		if len(features) < 2 && !complete {
			return errors.New("model feature lookup did not establish a unique result")
		}
		if len(features) == 1 {
			if err := addRepositoryFunctions(ctx, port, dispatch, request, *bound, &features[0]); err != nil {
				return err
			}
		}
	}

	reply, err := runInvestigation(ctx, request, features)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if port.Staged == nil {
		return errors.New("workflow reply channel is unavailable")
	}
	if err := sendOnUC06Port(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply}); err != nil {
		return fmt.Errorf("stage workflow reply: %w", err)
	}
	return nil
}

func inspectFeatures(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, request contracts.InvestigateFeature, bound brokercontracts.BoundModelSelection) (*brokercontracts.ModelEvidenceResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if port.ModelRequest == nil || port.ModelEvidence == nil {
		return nil, errors.New("model evidence port is unavailable")
	}
	call := &brokercontracts.ModelEvidenceCall{
		Scope: bound.Scope, ModelEntry: bound.ModelEntry, Operation: brokercontracts.ModelEvidenceOperationInspectFeatures,
		FeatureSelection: request.Selection,
	}
	if err := sendOnUC06Port(ctx, port.ModelRequest, call); err != nil {
		return nil, fmt.Errorf("send model evidence request: %w", err)
	}
	var result *brokercontracts.ModelEvidenceResult
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result = <-port.ModelEvidence:
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// The response-channel handoff synchronizes the gateway's exchange assignment on this request pointer.
	if result == nil {
		return nil, errors.New("model evidence provider returned no result")
	}
	if call.Exchange == nil || call.Exchange.InvocationId != dispatch.InvocationId || strings.TrimSpace(call.Exchange.RequestId) == "" || result.Exchange == nil || *result.Exchange != *call.Exchange {
		return nil, errors.New("model evidence exchange does not match the gateway assignment")
	}
	if result.Scope != call.Scope {
		return nil, errors.New("model evidence scope does not match the bound selection")
	}
	if result.Blocker != nil {
		return nil, fmt.Errorf("model evidence blocked: %s", *result.Blocker)
	}
	return result, nil
}

func addRepositoryFunctions(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, request contracts.InvestigateFeature, bound brokercontracts.BoundModelSelection, feature *brokercontracts.FeatureEvidence) error {
	scope := dispatch.RepositoryEvidenceScope
	if request.Repository == nil || scope == nil || strings.TrimSpace(request.Repository.SnapshotKey) == "" ||
		strings.TrimSpace(scope.ProjectId) == "" || strings.TrimSpace(scope.SnapshotId) == "" || scope.ProjectId != dispatch.Caller.ProjectId {
		feature.Gaps = appendGap(feature.Gaps, "missing function")
		return nil
	}
	if port.RepositoryRequest == nil || port.RepositoryEvidence == nil {
		feature.Gaps = appendGap(feature.Gaps, "missing function")
		return nil
	}
	call := &brokercontracts.RepositoryEvidenceCall{
		Scope: *scope, UseCaseId: "UC06", Selection: modelvalue.List[string]{feature.SelectionKey}, RelatedModel: &bound,
	}
	if err := sendOnUC06Port(ctx, port.RepositoryRequest, call); err != nil {
		return fmt.Errorf("send repository evidence request: %w", err)
	}
	var result *brokercontracts.RepositoryEvidenceResult
	select {
	case <-ctx.Done():
		return ctx.Err()
	case result = <-port.RepositoryEvidence:
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// The response-channel handoff synchronizes the gateway's exchange assignment on this request pointer.
	if result == nil || call.Exchange == nil || call.Exchange.InvocationId != dispatch.InvocationId || strings.TrimSpace(call.Exchange.RequestId) == "" || result.Exchange == nil || *result.Exchange != *call.Exchange || result.Scope != *scope || result.MatchedModel == nil || *result.MatchedModel != bound || result.MatchedFeatureKey == nil || *result.MatchedFeatureKey != feature.SelectionKey || result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == "" {
		feature.Gaps = appendGap(feature.Gaps, "missing function")
		return nil
	}
	feature.Gaps = append(feature.Gaps, result.Gaps...)
	invalidLink := false
	for _, link := range result.Links {
		if !link.EstablishedInScope || !slices.Contains(feature.Actions, link.ActionId) || strings.TrimSpace(link.FunctionId) == "" {
			invalidLink = true
			continue
		}
		feature.Functions = append(feature.Functions, link.FunctionId)
	}
	if invalidLink {
		feature.Gaps = appendGap(feature.Gaps, "unverified implementation link omitted")
	}
	if len(feature.Functions) == 0 {
		feature.Gaps = appendGap(feature.Gaps, "missing function")
	}
	return nil
}

func sendOnUC06Port[T any](ctx context.Context, port chan<- T, value T) (err error) {
	// A closed workflow port panics on send and has no separate close signal.
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = errors.New("workflow port channel is closed")
			}
		}
	}()
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- value:
		return nil
	}
}

func appendGap(gaps modelvalue.List[string], gap string) modelvalue.List[string] {
	if !slices.Contains(gaps, gap) {
		return append(gaps, gap)
	}
	return gaps
}

func runInvestigation(ctx context.Context, request contracts.InvestigateFeature, features modelvalue.List[brokercontracts.FeatureEvidence]) (contracts.InvestigationReply, error) {
	invocation, err := NewInvestigationInvocation(modelvalue.Slots{}, nil)
	if err != nil {
		return contracts.InvestigationReply{}, err
	}
	if _, err := invocation.Start(ctx); err != nil {
		return contracts.InvestigationReply{}, err
	}
	submission := codecontracts.InvestigationSubmission{
		Request:  codecontracts.InvestigationRequest{Selection: request.Selection, Symptoms: request.Symptoms},
		Features: features,
	}
	snapshot, err := invocation.SendInvestigationSubmission(ctx, submission)
	if err != nil {
		return contracts.InvestigationReply{}, err
	}
	if !snapshot.Accepted {
		return contracts.InvestigationReply{}, errors.New("investigation submission was not accepted")
	}
	if value := snapshot.Slots["clarification"]; value != nil {
		clarification, err := modelvalue.ToGo[string](value, nil)
		if err != nil {
			return contracts.InvestigationReply{}, fmt.Errorf("read investigation clarification: %w", err)
		}
		return contracts.InvestigationReply{Clarification: &clarification}, nil
	}
	if value := snapshot.Slots["context"]; value != nil {
		context, err := modelvalue.ToGo[codecontracts.InvestigationContext](value, nil)
		if err != nil {
			return contracts.InvestigationReply{}, fmt.Errorf("read investigation context: %w", err)
		}
		return contracts.InvestigationReply{Context: &context}, nil
	}
	return contracts.InvestigationReply{}, errors.New("investigation lifecycle returned neither clarification nor context")
}
