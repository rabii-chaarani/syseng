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

// RunImpactOwner handles UC12 calls through the controlled workflow port.
// Without a trusted delta provider it retains only impacts supported by the
// admitted repository snapshot and reports the missing delta as a gap.
func RunImpactOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	return runImpactOwner(ctx, port, nil)
}

// RunImpactOwnerWithDeltaProvider adds an internal trusted delta evidence
// source while preserving the pinned public AssessChangeImpact contract.
func RunImpactOwnerWithDeltaProvider(ctx context.Context, port brokercontracts.WorkflowDispatchPort, provider ImpactDeltaProvider) error {
	return runImpactOwner(ctx, port, provider)
}

func runImpactOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort, provider ImpactDeltaProvider) error {
	if ctx == nil {
		return errors.New("UC12 owner requires a context")
	}
	if port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC12 workflow dispatch port is incomplete")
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
			if err := handleImpactDispatch(ctx, port, dispatch, provider); err != nil {
				return fmt.Errorf("UC12 invocation %q: %w", dispatch.InvocationId, err)
			}
		}
	}
}

func handleImpactDispatch(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, provider ImpactDeltaProvider) error {
	request, ok := impactRequest(dispatch.Request)
	if !ok {
		return fmt.Errorf("unsupported workflow request %T", dispatch.Request)
	}
	if strings.TrimSpace(dispatch.InvocationId) == "" ||
		dispatch.Caller.Role != contracts.CallerRoleAgent ||
		strings.TrimSpace(dispatch.Caller.PrincipalId) == "" ||
		strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return errors.New("UC12 requires an authenticated agent caller")
	}
	scope := dispatch.RepositoryEvidenceScope
	if scope == nil || strings.TrimSpace(request.Repository.SnapshotKey) == "" ||
		strings.TrimSpace(scope.ProjectId) == "" || strings.TrimSpace(scope.SnapshotId) == "" ||
		scope.ProjectId != dispatch.Caller.ProjectId {
		return errors.New("UC12 repository scope is not bound to the authenticated call")
	}

	repository, generation, exchange, gaps, err := requestImpactRepositoryEvidence(ctx, port, dispatch, request, *scope)
	if err != nil {
		return err
	}
	change := codecontracts.SubmittedChange{Targets: slices.Clone(request.Targets)}
	if generation != "" && exchange != nil {
		delta, deltaGaps, deltaErr := resolveImpactDelta(ctx, provider, dispatch, request, *scope, generation, *exchange, repository)
		if deltaErr != nil {
			return deltaErr
		}
		gaps = append(gaps, deltaGaps...)
		if delta != nil {
			var normalizedGaps []string
			change, normalizedGaps = normalizeImpactChange(request.Targets, repository, *delta)
			gaps = append(gaps, normalizedGaps...)
		}
	} else if !slices.Contains(gaps, impactDeltaUnavailableGap) {
		gaps = append(gaps, impactDeltaUnavailableGap)
	}

	trace, err := runImpactLifecycle(ctx, repository, change)
	if err != nil {
		return err
	}
	terminal := retainImpactTerminal(trace, gaps)
	if err := ctx.Err(); err != nil {
		return err
	}
	return sendImpactValue(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{
		Reply:   terminal.publicReply(),
		Effects: modelvalue.List[brokercontracts.StagedEffect]{},
	}, "staged result")
}

func impactRequest(value contracts.WorkflowCall) (contracts.AssessChangeImpact, bool) {
	if request, ok := value.(contracts.AssessChangeImpact); ok {
		return request, true
	}
	if request, ok := value.(*contracts.AssessChangeImpact); ok && request != nil {
		return *request, true
	}
	return contracts.AssessChangeImpact{}, false
}

func runImpactLifecycle(ctx context.Context, repository brokercontracts.RepositoryEvidence, change codecontracts.SubmittedChange) (codecontracts.ImpactReport, error) {
	repositoryValue, err := modelvalue.FromGo(repository)
	if err != nil {
		return codecontracts.ImpactReport{}, fmt.Errorf("bind UC12 repository evidence: %w", err)
	}
	changeValue, err := modelvalue.FromGo(change)
	if err != nil {
		return codecontracts.ImpactReport{}, fmt.Errorf("bind UC12 submitted change: %w", err)
	}
	invocation, err := NewChangeImpactInvocation(modelvalue.Slots{"repository": repositoryValue, "change": changeValue}, nil)
	if err != nil {
		return codecontracts.ImpactReport{}, fmt.Errorf("create UC12 lifecycle: %w", err)
	}
	snapshot, err := invocation.Start(ctx)
	if err != nil {
		return codecontracts.ImpactReport{}, fmt.Errorf("run UC12 lifecycle: %w", err)
	}
	reportValue := snapshot.Slots["retained"]
	if reportValue == nil {
		return codecontracts.ImpactReport{}, errors.New("UC12 lifecycle returned no impact report")
	}
	report, err := modelvalue.ToGo[codecontracts.ImpactReport](reportValue, nil)
	if err != nil {
		return codecontracts.ImpactReport{}, fmt.Errorf("decode UC12 impact report: %w", err)
	}
	expectedState := impactCompleteReported
	if report.Incomplete {
		expectedState = impactPartialReported
	}
	if snapshot.State != expectedState {
		return codecontracts.ImpactReport{}, fmt.Errorf("UC12 lifecycle state %q does not match its impact report", snapshot.State)
	}
	return report, nil
}

func sendImpactValue[T any](ctx context.Context, lane chan<- T, value T, name string) (err error) {
	if lane == nil {
		return fmt.Errorf("UC12 %s lane is unavailable", name)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = fmt.Errorf("UC12 %s lane is closed", name)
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

func (terminal impactTerminal) publicReply() contracts.ChangeImpactReply {
	trace := terminal.assessment.trace
	unresolvedRelations := slices.Clone(trace.UnresolvedRelations)
	for _, gap := range terminal.assessment.unresolvedChangeEvidence {
		unresolvedRelations = appendImpactGap(unresolvedRelations, gap)
	}
	return contracts.ChangeImpactReply{
		Direct: trace.Direct, Downstream: trace.Downstream, UnresolvedTargets: trace.UnresolvedTargets,
		UnresolvedRelations: unresolvedRelations, Incomplete: terminal.state == impactPartialReported,
	}
}
