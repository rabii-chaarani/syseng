package codeevidence

import (
	"context"
	"errors"
	"fmt"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// RunTraceOwner handles one gateway-admitted UC09 dispatch and stages its modeled reply.
func RunTraceOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	if ctx == nil {
		return errors.New("UC09 owner requires a context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC09 workflow dispatch port is incomplete")
	}
	var dispatch brokercontracts.WorkflowDispatch
	select {
	case <-ctx.Done():
		return ctx.Err()
	case received, ok := <-port.Dispatch:
		if !ok {
			return errors.New("UC09 workflow dispatch port is closed")
		}
		dispatch = received
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	request, ok := traceRequest(dispatch.Request)
	if !ok {
		return fmt.Errorf("UC09 workflow dispatch request is %T", dispatch.Request)
	}
	binding, err := bindTraceSelection(dispatch, request)
	if err != nil {
		return err
	}

	endpoints, err := resolveTraceEndpoints(ctx, port, dispatch, binding)
	if err != nil {
		return err
	}
	var candidates modelvalue.List[brokercontracts.RealisationEvidence]
	if len(endpoints) == 1 && binding.Graph.Generation != nil {
		candidates, err = collectTraceCorrespondences(ctx, port, dispatch, binding, endpoints[0])
		if err != nil {
			return err
		}
		if endpoints[0].KnownOutside && len(candidates) != 0 {
			return errors.New("UC09 outside-scope proof conflicts with an established correspondence")
		}
	}

	reply, err := runTraceLifecycle(ctx, request.Selection, endpoints, candidates)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return sendTraceValue(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{
		Reply: contracts.CorrespondenceReply{
			Counterparts:     reply.Counterparts,
			ClarificationFor: reply.ClarificationFor,
			TraceGapFor:      reply.TraceGapFor,
			OutsideScopeFor:  reply.OutsideScopeFor,
		},
		Effects: modelvalue.List[brokercontracts.StagedEffect]{},
	}, "staged result")
}

func traceRequest(value contracts.WorkflowCall) (contracts.TraceCorrespondences, bool) {
	if request, ok := value.(contracts.TraceCorrespondences); ok {
		return request, true
	}
	if request, ok := value.(*contracts.TraceCorrespondences); ok && request != nil {
		return *request, true
	}
	return contracts.TraceCorrespondences{}, false
}

func bindTraceSelection(dispatch brokercontracts.WorkflowDispatch, request contracts.TraceCorrespondences) (brokercontracts.TraceEvidenceBinding, error) {
	if strings.TrimSpace(dispatch.InvocationId) == "" || dispatch.Caller.Role != contracts.CallerRoleEngineer ||
		strings.TrimSpace(dispatch.Caller.PrincipalId) == "" || strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return brokercontracts.TraceEvidenceBinding{}, errors.New("UC09 requires an authenticated engineer caller")
	}
	if strings.TrimSpace(request.Model.SnapshotKey) == "" || strings.TrimSpace(request.Model.ModelEntry) == "" ||
		strings.TrimSpace(request.Repository.SnapshotKey) == "" || strings.TrimSpace(request.Selection) == "" {
		return brokercontracts.TraceEvidenceBinding{}, errors.New("UC09 trace request selection is incomplete")
	}
	if request.EndpointKind != brokercontracts.EndpointKindFunctionEndpoint && request.EndpointKind != brokercontracts.EndpointKindActionEndpoint {
		return brokercontracts.TraceEvidenceBinding{}, errors.New("UC09 trace endpoint kind is invalid")
	}
	model := dispatch.ModelEvidenceSelection
	repository := dispatch.RepositoryEvidenceScope
	graph := dispatch.TraceRepositoryGraph
	if model == nil || repository == nil || graph == nil {
		return brokercontracts.TraceEvidenceBinding{}, errors.New("UC09 trace selection has no independently resolved provider receipts")
	}
	if strings.TrimSpace(model.Scope.ProjectId) == "" || strings.TrimSpace(model.Scope.SnapshotId) == "" ||
		strings.TrimSpace(model.ModelEntry) == "" || model.Scope.ProjectId != dispatch.Caller.ProjectId ||
		strings.TrimSpace(repository.ProjectId) == "" || strings.TrimSpace(repository.SnapshotId) == "" ||
		repository.ProjectId != dispatch.Caller.ProjectId {
		return brokercontracts.TraceEvidenceBinding{}, errors.New("UC09 trace provider receipts do not match the authenticated project")
	}
	if err := validateTraceGraphSelection(*graph); err != nil {
		return brokercontracts.TraceEvidenceBinding{}, err
	}
	return brokercontracts.TraceEvidenceBinding{
		Model:        *model,
		Repository:   *repository,
		Graph:        copyTraceGraphSelection(*graph),
		EndpointKind: request.EndpointKind,
		SelectionKey: request.Selection,
	}, nil
}

func validateTraceGraphSelection(graph brokercontracts.TraceRepositoryGraphSelection) error {
	if graph.Generation != nil {
		if strings.TrimSpace(*graph.Generation) == "" || (graph.Unavailable != nil && *graph.Unavailable) {
			return errors.New("UC09 resolved graph receipt is malformed")
		}
		return nil
	}
	if graph.Unavailable != nil && *graph.Unavailable {
		return nil
	}
	return errors.New("UC09 resolved graph receipt is missing")
}

func copyTraceGraphSelection(graph brokercontracts.TraceRepositoryGraphSelection) brokercontracts.TraceRepositoryGraphSelection {
	copy := brokercontracts.TraceRepositoryGraphSelection{}
	if graph.Generation != nil {
		generation := *graph.Generation
		copy.Generation = &generation
	}
	if graph.Unavailable != nil {
		unavailable := *graph.Unavailable
		copy.Unavailable = &unavailable
	}
	return copy
}
