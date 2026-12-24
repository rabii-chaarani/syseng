package codeevidence

import (
	"context"
	"slices"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type impactEvidenceSnapshot struct {
	repository      brokercontracts.RepositoryEvidence
	graphGeneration string
	exchange        brokercontracts.EvidenceExchange
	verified        bool
}

func readImpactEvidenceSnapshot(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, scope brokercontracts.EvidenceScope, targets modelvalue.List[string]) (impactEvidenceSnapshot, []string, error) {
	call := &brokercontracts.RepositoryEvidenceCall{
		Scope: scope, UseCaseId: "UC12", Selection: slices.Clone(targets), Uc12: brokercontracts.ReadImpactSnapshot{},
	}
	result, gaps, err := requestImpactEvidenceResult(ctx, port, dispatch.InvocationId, call, impactEvidenceSnapshotUnavailableGap)
	if err != nil || result == nil {
		return impactEvidenceSnapshot{}, appendImpactGap(gaps, impactEvidenceSnapshotUnavailableGap), err
	}
	if _, ok := result.Uc12.(brokercontracts.ImpactSnapshotObservation); !ok {
		gaps = appendImpactGap(gaps, impactEvidenceSnapshotUnavailableGap)
		return impactEvidenceSnapshot{}, gaps, nil
	}
	gaps = appendRepositoryProviderGaps(gaps, result.Gaps)
	if result.Dependencies == nil || result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == "" {
		gaps = appendImpactGap(gaps, impactEvidenceSnapshotUnavailableGap)
		return impactEvidenceSnapshot{}, gaps, nil
	}
	return impactEvidenceSnapshot{
		repository: *result.Dependencies, graphGeneration: *result.GraphGeneration,
		exchange: *call.Exchange, verified: true,
	}, gaps, nil
}

func requestImpactEvidenceResult(ctx context.Context, port brokercontracts.WorkflowDispatchPort, invocationID string, call *brokercontracts.RepositoryEvidenceCall, unavailableGap string) (*brokercontracts.RepositoryEvidenceResult, []string, error) {
	if port.RepositoryRequest == nil || port.RepositoryEvidence == nil {
		return nil, []string{unavailableGap}, nil
	}
	if err := sendImpactValue(ctx, port.RepositoryRequest, call, "repository evidence request"); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, nil, ctxErr
		}
		return nil, []string{unavailableGap}, nil
	}
	var result *brokercontracts.RepositoryEvidenceResult
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case received, open := <-port.RepositoryEvidence:
		if open {
			result = received
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if result == nil || result.Scope != call.Scope || !impactEvidenceExchangeMatches(invocationID, call.Exchange, result.Exchange) {
		return nil, []string{unavailableGap}, nil
	}
	return result, nil, nil
}

func impactEvidenceBaseScope(request contracts.AssessChangeImpactWithEvidenceCall, dispatch brokercontracts.WorkflowDispatch, head brokercontracts.EvidenceScope) (*brokercontracts.EvidenceScope, bool) {
	if request.CompletedBase == nil || strings.TrimSpace(request.CompletedBase.SnapshotKey) == "" || dispatch.CompletedBaseScope == nil {
		return nil, false
	}
	base := *dispatch.CompletedBaseScope
	if base.ProjectId != head.ProjectId || strings.TrimSpace(base.SnapshotId) == "" {
		return nil, false
	}
	return &base, true
}

type impactEvidenceComparison struct {
	evidence      brokercontracts.CompletedImpactComparison
	deltaVerified bool
}

func readImpactEvidenceComparison(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, head, base brokercontracts.EvidenceScope, snapshot impactEvidenceSnapshot, targets modelvalue.List[string]) (*impactEvidenceComparison, []string, error) {
	call := &brokercontracts.RepositoryEvidenceCall{
		Scope: head, UseCaseId: "UC12", Selection: slices.Clone(targets),
		Uc12: brokercontracts.CompareCompletedImpactChange{Base: base},
	}
	result, gaps, err := requestImpactEvidenceResult(ctx, port, dispatch.InvocationId, call, impactEvidenceComparisonUnavailableGap)
	if err != nil || result == nil {
		return nil, gaps, err
	}
	if call.Exchange == nil || *call.Exchange == snapshot.exchange {
		return nil, appendImpactGap(gaps, impactEvidenceComparisonUnavailableGap), nil
	}
	comparison, ok := result.Uc12.(brokercontracts.CompletedImpactComparison)
	if !ok || comparison.Base != base {
		return nil, appendImpactGap(gaps, impactEvidenceComparisonUnavailableGap), nil
	}
	if result.Dependencies != nil || (result.GraphGeneration != nil && *result.GraphGeneration != snapshot.graphGeneration) {
		return nil, []string{impactEvidenceComparisonUnavailableGap}, nil
	}
	if comparison.Delta != nil && (result.GraphGeneration == nil || comparison.BaseGraphGeneration == nil || strings.TrimSpace(*comparison.BaseGraphGeneration) == "") {
		return nil, []string{impactEvidenceComparisonUnavailableGap}, nil
	}
	gaps = appendRepositoryProviderGaps(gaps, result.Gaps)
	if comparison.Delta == nil {
		gaps = appendImpactGap(gaps, impactEvidenceComparisonUnavailableGap)
	}
	return &impactEvidenceComparison{evidence: comparison, deltaVerified: comparison.Delta != nil}, gaps, nil
}
