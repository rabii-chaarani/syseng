package codeevidence

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// RunLocateEditTargetsOwner handles one gateway dispatch and stages its modeled reply.
func RunLocateEditTargetsOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	if ctx == nil {
		return errors.New("UC13 owner requires a context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC13 workflow dispatch port is incomplete")
	}
	var dispatch brokercontracts.WorkflowDispatch
	select {
	case <-ctx.Done():
		return ctx.Err()
	case received, ok := <-port.Dispatch:
		if !ok {
			return errors.New("UC13 workflow dispatch port is closed")
		}
		dispatch = received
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(dispatch.InvocationId) == "" ||
		dispatch.Caller.Role != contracts.CallerRoleAgent ||
		strings.TrimSpace(dispatch.Caller.PrincipalId) == "" ||
		strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return errors.New("UC13 requires an authenticated agent caller")
	}
	request, ok := dispatch.Request.(contracts.LocateEditTargets)
	if !ok {
		if pointer, pointerOK := dispatch.Request.(*contracts.LocateEditTargets); pointerOK && pointer != nil {
			request = *pointer
		} else {
			return fmt.Errorf("UC13 workflow dispatch request is %T", dispatch.Request)
		}
	}

	var targets modelvalue.List[brokercontracts.EditEvidence]
	scope := dispatch.RepositoryEvidenceScope
	if scope != nil && scope.ProjectId != "" && scope.ProjectId != dispatch.Caller.ProjectId {
		return errors.New("UC13 repository snapshot is outside the authenticated project")
	}
	if strings.TrimSpace(request.Repository.SnapshotKey) != "" && scope != nil &&
		strings.TrimSpace(scope.ProjectId) != "" && strings.TrimSpace(scope.SnapshotId) != "" &&
		port.RepositoryRequest != nil && port.RepositoryEvidence != nil {
		call := &brokercontracts.RepositoryEvidenceCall{
			Scope:     *scope,
			UseCaseId: "UC13",
			Selection: slices.Clone(request.Intent.RequiredRoles),
		}
		if err := sendUC13Value(ctx, port.RepositoryRequest, call, "repository request"); err != nil {
			return err
		}
		var result *brokercontracts.RepositoryEvidenceResult
		select {
		case <-ctx.Done():
			return ctx.Err()
		case received, open := <-port.RepositoryEvidence:
			if open {
				result = received
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if result != nil && uc13EvidenceExchangeMatches(dispatch.InvocationId, call.Exchange, result.Exchange) &&
			result.Scope == *scope && result.GraphGeneration != nil && strings.TrimSpace(*result.GraphGeneration) != "" {
			targets = qualifiedUC13Targets(result.EditTargets)
		}
	}

	reply, err := runEditTargetLifecycle(ctx, request.Intent, targets)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return sendUC13Value(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{
		Reply:   contracts.EditLocationReply{Complete: reply.Complete, Targets: reply.Targets, Gaps: reply.Gaps},
		Effects: modelvalue.List[brokercontracts.StagedEffect]{},
	}, "staged result")
}

func qualifiedUC13Targets(candidates modelvalue.List[brokercontracts.EditEvidence]) modelvalue.List[brokercontracts.EditEvidence] {
	incompleteRoles := make(map[string]struct{})
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.EditRole) == "" || strings.TrimSpace(candidate.QualifiedName) == "" ||
			strings.TrimSpace(candidate.Location) == "" || strings.TrimSpace(candidate.Relevance) == "" {
			incompleteRoles[candidate.EditRole] = struct{}{}
		}
	}
	if len(incompleteRoles) == 0 {
		return candidates
	}
	// An incomplete candidate leaves its role unresolved even when another candidate is exact.
	qualified := make(modelvalue.List[brokercontracts.EditEvidence], 0, len(candidates))
	for _, candidate := range candidates {
		if _, incomplete := incompleteRoles[candidate.EditRole]; !incomplete {
			qualified = append(qualified, candidate)
		}
	}
	return qualified
}

func uc13EvidenceExchangeMatches(invocationID string, request, response *brokercontracts.EvidenceExchange) bool {
	if request == nil || response == nil {
		return request == nil && response == nil
	}
	return request.InvocationId == invocationID && strings.TrimSpace(request.RequestId) != "" && *request == *response
}

func runEditTargetLifecycle(ctx context.Context, intent codecontracts.EditIntent, evidence modelvalue.List[brokercontracts.EditEvidence]) (codecontracts.EditTargetReply, error) {
	intentValue, err := modelvalue.FromGo(intent)
	if err != nil {
		return codecontracts.EditTargetReply{}, fmt.Errorf("encode UC13 edit intent: %w", err)
	}
	evidenceValue, err := modelvalue.FromGo(evidence)
	if err != nil {
		return codecontracts.EditTargetReply{}, fmt.Errorf("encode UC13 repository evidence: %w", err)
	}
	invocation, err := NewEditTargetInvocation(modelvalue.Slots{"intent": intentValue, "evidence": evidenceValue}, modelruntime.Providers{})
	if err != nil {
		return codecontracts.EditTargetReply{}, fmt.Errorf("create UC13 lifecycle: %w", err)
	}
	snapshot, err := invocation.Start(ctx)
	if err != nil {
		return codecontracts.EditTargetReply{}, fmt.Errorf("run UC13 lifecycle: %w", err)
	}
	reply, err := modelvalue.ToGo[codecontracts.EditTargetReply](snapshot.Slots["reply"], nil)
	if err != nil {
		return codecontracts.EditTargetReply{}, fmt.Errorf("decode UC13 lifecycle reply: %w", err)
	}
	if (snapshot.State == "completeReply") != reply.Complete || (snapshot.State != "completeReply" && snapshot.State != "incompleteReply") {
		return codecontracts.EditTargetReply{}, fmt.Errorf("UC13 lifecycle state %q does not match its typed reply", snapshot.State)
	}
	return reply, nil
}

func sendUC13Value[T any](ctx context.Context, lane chan<- T, value T, name string) (err error) {
	if lane == nil {
		return fmt.Errorf("UC13 %s lane is unavailable", name)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = fmt.Errorf("UC13 %s lane is closed", name)
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case lane <- value:
		return nil
	}
}
