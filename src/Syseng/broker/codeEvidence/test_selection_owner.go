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

// RunTestSelectionOwner handles UC11 calls delivered through the controlled workflow port.
func RunTestSelectionOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	if ctx == nil {
		return errors.New("UC11 owner requires a context")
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
			if err := handleTestSelection(ctx, port, dispatch); err != nil {
				return fmt.Errorf("UC11 invocation %q: %w", dispatch.InvocationId, err)
			}
		}
	}
}

func handleTestSelection(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch) error {
	request, ok := dispatch.Request.(contracts.SelectTests)
	if !ok {
		return fmt.Errorf("unsupported workflow request %T", dispatch.Request)
	}
	if strings.TrimSpace(dispatch.InvocationId) == "" || dispatch.Caller.Role != contracts.CallerRoleAgent ||
		strings.TrimSpace(dispatch.Caller.PrincipalId) == "" || strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return errors.New("test selection requires an authenticated agent caller")
	}
	scope := dispatch.RepositoryEvidenceScope
	if scope == nil || strings.TrimSpace(request.Repository.SnapshotKey) == "" ||
		strings.TrimSpace(scope.ProjectId) == "" || strings.TrimSpace(scope.SnapshotId) == "" ||
		scope.ProjectId != dispatch.Caller.ProjectId {
		return errors.New("test selection repository scope is not bound to the request and caller")
	}
	if port.Staged == nil {
		return errors.New("workflow reply channel is unavailable")
	}
	if port.RepositoryRequest == nil || port.RepositoryEvidence == nil {
		return errors.New("repository evidence port is unavailable")
	}

	change, err := requestTestSelectionEvidence(ctx, port, dispatch, request, *scope)
	if err != nil {
		return err
	}
	reply, err := runTestSelectionLifecycle(ctx, *change, request.ChangedPaths)
	if err != nil {
		return err
	}
	return sendOnUC06Port(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply})
}

func requestTestSelectionEvidence(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, request contracts.SelectTests, scope brokercontracts.EvidenceScope) (*brokercontracts.ChangeEvidence, error) {
	call := &brokercontracts.RepositoryEvidenceCall{
		Scope: scope, UseCaseId: "UC11", Selection: slices.Clone(request.ChangedPaths),
	}
	if err := sendOnUC06Port(ctx, port.RepositoryRequest, call); err != nil {
		return nil, fmt.Errorf("send repository evidence request: %w", err)
	}
	var result *brokercontracts.RepositoryEvidenceResult
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case received, ok := <-port.RepositoryEvidence:
		if !ok {
			return nil, errors.New("repository evidence channel is closed")
		}
		result = received
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if result == nil {
		return nil, errors.New("repository evidence provider returned no result")
	}
	assigned, returned := call.Exchange, result.Exchange
	if assigned != nil || returned != nil {
		if assigned == nil || returned == nil || assigned.InvocationId != dispatch.InvocationId ||
			strings.TrimSpace(assigned.RequestId) == "" || *assigned != *returned {
			return nil, errors.New("repository evidence exchange does not match the gateway assignment")
		}
	}
	if result.Scope != scope {
		return nil, errors.New("repository evidence scope does not match the admitted scope")
	}
	graphUnavailable := result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == ""
	if graphUnavailable || result.Change == nil {
		reason := strings.TrimSpace(strings.Join(result.Gaps, ", "))
		if result.Change != nil && result.Change.UnavailableReason != nil && strings.TrimSpace(*result.Change.UnavailableReason) != "" {
			reason = *result.Change.UnavailableReason
		}
		if reason == "" {
			reason = "repository change evidence is unavailable"
			if graphUnavailable {
				reason = "repository evidence graph generation is unavailable"
			}
		}
		return &brokercontracts.ChangeEvidence{StateId: scope.SnapshotId, UnavailableReason: &reason}, nil
	}
	return result.Change, nil
}

func runTestSelectionLifecycle(ctx context.Context, change brokercontracts.ChangeEvidence, paths modelvalue.List[string]) (contracts.TestSelectionReply, error) {
	state, err := modelvalue.FromGo(change)
	if err != nil {
		return contracts.TestSelectionReply{}, fmt.Errorf("bind repository change evidence: %w", err)
	}
	submittedPaths, err := modelvalue.FromGo(paths)
	if err != nil {
		return contracts.TestSelectionReply{}, fmt.Errorf("bind submitted changed paths: %w", err)
	}
	invocation, err := NewTestSelectionInvocation(modelvalue.Slots{"submittedState": state, "submittedPaths": submittedPaths}, nil)
	if err != nil {
		return contracts.TestSelectionReply{}, fmt.Errorf("create UC11 lifecycle: %w", err)
	}
	snapshot, err := invocation.Start(ctx)
	if err != nil {
		return contracts.TestSelectionReply{}, fmt.Errorf("run UC11 lifecycle: %w", err)
	}
	value := snapshot.Slots["retainedReply"]
	if value == nil {
		return contracts.TestSelectionReply{}, errors.New("UC11 lifecycle returned no selection reply")
	}
	selection, err := modelvalue.ToGo[codecontracts.SelectionReply](value, nil)
	if err != nil {
		return contracts.TestSelectionReply{}, fmt.Errorf("read UC11 lifecycle reply: %w", err)
	}
	return contracts.TestSelectionReply{
		TestsToUpdate: selection.TestsToUpdate, TestsToRun: selection.TestsToRun,
		UnresolvedPaths: selection.UnresolvedPaths, UpdateEvidenceGaps: selection.UpdateEvidenceGaps,
		RunEvidenceGaps: selection.RunEvidenceGaps, EstablishedEmptyUpdates: selection.EstablishedEmptyUpdates,
		EstablishedEmptyRuns: selection.EstablishedEmptyRuns, UpdatesIncomplete: selection.UpdatesIncomplete,
		RunsIncomplete: selection.RunsIncomplete,
	}, nil
}
