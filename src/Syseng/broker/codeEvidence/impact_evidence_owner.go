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
)

const (
	impactEvidenceSnapshotUnavailableGap   = "repository snapshot evidence unavailable"
	impactEvidenceComparisonUnavailableGap = "completed change comparison unavailable"
	impactEvidenceProposalUnavailableGap   = "proposed dependency facts unavailable"
)

// RunImpactEvidenceOwner handles the typed UC12 R3 evidence contract.
func RunImpactEvidenceOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	if ctx == nil {
		return errors.New("UC12 evidence owner requires a context")
	}
	if !brokercontracts.ImpactEvidenceEnabled() {
		return errors.New("UC12 evidence is disabled")
	}
	if port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC12 evidence workflow dispatch port is incomplete")
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case dispatch, open := <-port.Dispatch:
			if err := ctx.Err(); err != nil {
				return err
			}
			if !open {
				return nil
			}
			if err := handleImpactEvidenceDispatch(ctx, port, dispatch); err != nil {
				return fmt.Errorf("UC12 evidence invocation %q: %w", dispatch.InvocationId, err)
			}
		}
	}
}

func handleImpactEvidenceDispatch(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch) error {
	request, ok := impactEvidenceRequest(dispatch.Request)
	if !ok {
		return fmt.Errorf("unsupported UC12 evidence request %T", dispatch.Request)
	}
	if err := validateImpactDispatch(dispatch, request); err != nil {
		return err
	}
	input := impactSubmission{change: codecontracts.SubmittedChange{Targets: slices.Clone(request.Targets)}}
	if err := input.observe(ctx, port, dispatch, request); err != nil {
		return err
	}
	assessment, err := runImpactEvidenceAssessment(ctx, input.snapshot.repository, input.change, input.gaps, input.comparison)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	reply := input.reply(request.Kind, dispatch.RepositoryEvidenceScope, assessment.terminal)
	return sendImpactValue(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply}, "typed impact result")
}

func validateImpactDispatch(dispatch brokercontracts.WorkflowDispatch, request contracts.AssessChangeImpactWithEvidenceCall) error {
	if strings.TrimSpace(dispatch.InvocationId) == "" || dispatch.Caller.Role != contracts.CallerRoleAgent ||
		strings.TrimSpace(dispatch.Caller.PrincipalId) == "" || strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return errors.New("UC12 evidence requires an authenticated agent caller")
	}
	scope := dispatch.RepositoryEvidenceScope
	if strings.TrimSpace(request.Repository.SnapshotKey) == "" || (scope != nil && (scope.ProjectId != dispatch.Caller.ProjectId || strings.TrimSpace(scope.SnapshotId) == "")) {
		return errors.New("UC12 evidence head scope is not bound to the authenticated call")
	}
	if request.Kind != contracts.ImpactChangeKindProposed && request.Kind != contracts.ImpactChangeKindCompleted {
		return fmt.Errorf("unsupported UC12 impact change kind %q", request.Kind)
	}
	if (request.Kind == contracts.ImpactChangeKindProposed && (request.CompletedBase != nil || dispatch.CompletedBaseScope != nil)) ||
		(request.Kind == contracts.ImpactChangeKindCompleted && request.Proposal != nil) {
		return errors.New("UC12 evidence request contains facts for another change kind")
	}

	return nil
}

func impactEvidenceRequest(value contracts.WorkflowCall) (contracts.AssessChangeImpactWithEvidenceCall, bool) {
	if request, ok := value.(contracts.AssessChangeImpactWithEvidenceCall); ok {
		return request, true
	}
	if request, ok := value.(*contracts.AssessChangeImpactWithEvidenceCall); ok && request != nil {
		return *request, true
	}
	return contracts.AssessChangeImpactWithEvidenceCall{}, false
}
