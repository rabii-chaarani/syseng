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

const impactDeltaUnavailableGap = "change delta evidence unavailable"

// ImpactDeltaKind identifies the trusted basis for a normalized change delta.
type ImpactDeltaKind string

const (
	ImpactDeltaKindProposed  ImpactDeltaKind = "proposed"
	ImpactDeltaKindCompleted ImpactDeltaKind = "completed"
)

// ImpactDeltaRequest binds delta qualification to the admitted call and the
// exact repository evidence generation used by the pinned assessment.
// Providers must use typed, trusted proposal or comparison evidence. The
// optional free-text call description is not evidence of a delta or its kind.
type ImpactDeltaRequest struct {
	InvocationId    string
	Exchange        brokercontracts.EvidenceExchange
	Call            contracts.AssessChangeImpact
	Scope           brokercontracts.EvidenceScope
	GraphGeneration string
	Repository      brokercontracts.RepositoryEvidence
}

// ImpactDeltaReceipt carries normalized change evidence from a trusted
// provider. Completed evidence is valid only with an immutable base scope and
// its graph generation as well as the current head scope and generation.
type ImpactDeltaReceipt struct {
	Exchange            brokercontracts.EvidenceExchange
	Kind                ImpactDeltaKind
	Scope               brokercontracts.EvidenceScope
	GraphGeneration     string
	BaseScope           *brokercontracts.EvidenceScope
	BaseGraphGeneration *string
	Change              codecontracts.SubmittedChange
}

// ImpactDeltaProvider resolves proposed or completed delta evidence from a
// trusted source. The provider must return an error when the evidence is not
// bound to the request's exact scope, generation, and exchange.
type ImpactDeltaProvider interface {
	ResolveImpactDelta(context.Context, ImpactDeltaRequest) (ImpactDeltaReceipt, error)
}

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

	report, err := runImpactLifecycle(ctx, repository, change)
	if err != nil {
		return err
	}
	for _, gap := range gaps {
		report.UnresolvedRelations = appendImpactGap(report.UnresolvedRelations, gap)
	}
	if len(gaps) > 0 {
		report.Incomplete = true
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return sendImpactValue(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{
		Reply: contracts.ChangeImpactReply{
			Direct: report.Direct, Downstream: report.Downstream,
			UnresolvedTargets: report.UnresolvedTargets, UnresolvedRelations: report.UnresolvedRelations,
			Incomplete: report.Incomplete,
		},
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

func requestImpactRepositoryEvidence(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, request contracts.AssessChangeImpact, scope brokercontracts.EvidenceScope) (brokercontracts.RepositoryEvidence, string, *brokercontracts.EvidenceExchange, []string, error) {
	gaps := []string{}
	if port.RepositoryRequest == nil || port.RepositoryEvidence == nil {
		return brokercontracts.RepositoryEvidence{}, "", nil, []string{"repository dependency evidence unavailable", impactDeltaUnavailableGap}, nil
	}
	call := &brokercontracts.RepositoryEvidenceCall{
		Scope: scope, UseCaseId: "UC12", Selection: slices.Clone(request.Targets),
	}
	if err := sendImpactValue(ctx, port.RepositoryRequest, call, "repository request"); err != nil {
		if ctx.Err() != nil {
			return brokercontracts.RepositoryEvidence{}, "", nil, nil, ctx.Err()
		}
		return brokercontracts.RepositoryEvidence{}, "", nil, []string{"repository dependency evidence unavailable", impactDeltaUnavailableGap}, nil
	}
	var result *brokercontracts.RepositoryEvidenceResult
	select {
	case <-ctx.Done():
		return brokercontracts.RepositoryEvidence{}, "", nil, nil, ctx.Err()
	case received, open := <-port.RepositoryEvidence:
		if open {
			result = received
		}
	}
	if err := ctx.Err(); err != nil {
		return brokercontracts.RepositoryEvidence{}, "", nil, nil, err
	}
	if result == nil {
		return brokercontracts.RepositoryEvidence{}, "", nil, []string{"repository dependency evidence unavailable", impactDeltaUnavailableGap}, nil
	}
	if result.Scope != scope {
		return brokercontracts.RepositoryEvidence{}, "", nil, nil, errors.New("repository evidence scope does not match the admitted UC12 scope")
	}
	if !impactEvidenceExchangeMatches(dispatch.InvocationId, call.Exchange, result.Exchange) {
		return brokercontracts.RepositoryEvidence{}, "", nil, nil, errors.New("repository evidence exchange does not match the UC12 assignment")
	}
	exchange := *call.Exchange
	if result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == "" || result.Dependencies == nil {
		gaps = append(gaps, "repository dependency evidence unavailable", impactDeltaUnavailableGap)
		gaps = appendRepositoryProviderGaps(gaps, result.Gaps)
		return brokercontracts.RepositoryEvidence{}, "", &exchange, gaps, nil
	}
	gaps = appendRepositoryProviderGaps(gaps, result.Gaps)
	return *result.Dependencies, strings.TrimSpace(*result.GraphGeneration), &exchange, gaps, nil
}

func appendRepositoryProviderGaps(gaps []string, providerGaps modelvalue.List[string]) []string {
	for _, gap := range providerGaps {
		gap = strings.TrimSpace(gap)
		if gap != "" {
			gaps = appendImpactGap(gaps, "repository evidence gap: "+gap)
		}
	}
	return gaps
}

func resolveImpactDelta(ctx context.Context, provider ImpactDeltaProvider, dispatch brokercontracts.WorkflowDispatch, call contracts.AssessChangeImpact, scope brokercontracts.EvidenceScope, generation string, exchange brokercontracts.EvidenceExchange, repository brokercontracts.RepositoryEvidence) (*ImpactDeltaReceipt, []string, error) {
	if provider == nil {
		return nil, []string{impactDeltaUnavailableGap}, nil
	}
	input := ImpactDeltaRequest{
		InvocationId: dispatch.InvocationId, Exchange: exchange, Call: call,
		Scope: scope, GraphGeneration: generation, Repository: repository,
	}
	receipt, err := provider.ResolveImpactDelta(ctx, input)
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if err != nil || !validImpactDeltaReceipt(input, receipt) {
		return nil, []string{impactDeltaUnavailableGap}, nil
	}
	return &receipt, nil, nil
}

func validImpactDeltaReceipt(request ImpactDeltaRequest, receipt ImpactDeltaReceipt) bool {
	if receipt.Exchange != request.Exchange || receipt.Exchange.InvocationId != request.InvocationId ||
		strings.TrimSpace(receipt.Exchange.RequestId) == "" || receipt.Scope != request.Scope ||
		receipt.GraphGeneration == "" || receipt.GraphGeneration != request.GraphGeneration {
		return false
	}
	switch receipt.Kind {
	case ImpactDeltaKindProposed:
		return receipt.BaseScope == nil && receipt.BaseGraphGeneration == nil
	case ImpactDeltaKindCompleted:
		return receipt.BaseScope != nil && receipt.BaseScope.ProjectId == request.Scope.ProjectId &&
			strings.TrimSpace(receipt.BaseScope.SnapshotId) != "" && receipt.BaseScope.SnapshotId != request.Scope.SnapshotId &&
			receipt.BaseGraphGeneration != nil && strings.TrimSpace(*receipt.BaseGraphGeneration) != ""
	default:
		return false
	}
}

func normalizeImpactChange(targets modelvalue.List[string], repository brokercontracts.RepositoryEvidence, receipt ImpactDeltaReceipt) (codecontracts.SubmittedChange, []string) {
	change := codecontracts.SubmittedChange{
		Targets:           distinctImpactStrings(append(slices.Clone(targets), receipt.Change.Targets...)),
		EvidencedElements: distinctImpactStrings(receipt.Change.EvidencedElements),
	}
	gaps := []string{}
	if receipt.Kind == ImpactDeltaKindCompleted {
		if len(receipt.Change.Relations) > 0 {
			gaps = append(gaps, "completed delta included proposal-only relation facts")
		}
		return change, gaps
	}

	knownElements := make(map[string]struct{}, len(repository.Elements)+len(change.EvidencedElements))
	for _, element := range repository.Elements {
		knownElements[element] = struct{}{}
	}
	for _, element := range change.EvidencedElements {
		if strings.TrimSpace(element) == "" {
			gaps = appendImpactGap(gaps, "proposed delta included an empty evidenced element")
			continue
		}
		knownElements[element] = struct{}{}
	}
	currentRelations := make(map[string]struct{}, len(repository.Relations))
	for _, relation := range repository.Relations {
		if relation.Identity != "" {
			currentRelations[relation.Identity] = struct{}{}
		}
	}
	for _, identity := range distinctImpactStrings(receipt.Change.Superseded) {
		if _, established := currentRelations[identity]; !established {
			gaps = appendImpactGap(gaps, "proposed delta supersedes an unobserved relation: "+identity)
			continue
		}
		change.Superseded = append(change.Superseded, identity)
	}
	seenRelations := make(map[string]struct{}, len(receipt.Change.Relations))
	for _, relation := range receipt.Change.Relations {
		if strings.TrimSpace(relation.Identity) == "" || strings.TrimSpace(relation.Origin) == "" || relation.Affected == nil || strings.TrimSpace(*relation.Affected) == "" {
			gaps = appendImpactGap(gaps, "proposed delta included an incomplete relation")
			continue
		}
		if _, duplicate := seenRelations[relation.Identity]; duplicate {
			gaps = appendImpactGap(gaps, "proposed delta repeated relation identity: "+relation.Identity)
			continue
		}
		seenRelations[relation.Identity] = struct{}{}
		if _, originKnown := knownElements[relation.Origin]; !originKnown {
			gaps = appendImpactGap(gaps, "proposed relation origin is unsupported: "+relation.Identity)
			continue
		}
		if _, affectedKnown := knownElements[*relation.Affected]; !affectedKnown {
			gaps = appendImpactGap(gaps, "proposed relation endpoint is unsupported: "+relation.Identity)
			continue
		}
		if _, collision := currentRelations[relation.Identity]; collision && !slices.Contains(change.Superseded, relation.Identity) {
			gaps = appendImpactGap(gaps, "proposed relation identity collides with the repository: "+relation.Identity)
			continue
		}
		change.Relations = append(change.Relations, relation)
	}
	return change, gaps
}

func distinctImpactStrings(values modelvalue.List[string]) modelvalue.List[string] {
	if len(values) == 0 {
		return modelvalue.List[string]{}
	}
	result := make(modelvalue.List[string], 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func runImpactLifecycle(ctx context.Context, repository brokercontracts.RepositoryEvidence, change codecontracts.SubmittedChange) (contracts.ChangeImpactReply, error) {
	repositoryValue, err := modelvalue.FromGo(repository)
	if err != nil {
		return contracts.ChangeImpactReply{}, fmt.Errorf("bind UC12 repository evidence: %w", err)
	}
	changeValue, err := modelvalue.FromGo(change)
	if err != nil {
		return contracts.ChangeImpactReply{}, fmt.Errorf("bind UC12 submitted change: %w", err)
	}
	invocation, err := NewChangeImpactInvocation(modelvalue.Slots{"repository": repositoryValue, "change": changeValue}, nil)
	if err != nil {
		return contracts.ChangeImpactReply{}, fmt.Errorf("create UC12 lifecycle: %w", err)
	}
	snapshot, err := invocation.Start(ctx)
	if err != nil {
		return contracts.ChangeImpactReply{}, fmt.Errorf("run UC12 lifecycle: %w", err)
	}
	reportValue := snapshot.Slots["retained"]
	if reportValue == nil {
		return contracts.ChangeImpactReply{}, errors.New("UC12 lifecycle returned no impact report")
	}
	report, err := modelvalue.ToGo[codecontracts.ImpactReport](reportValue, nil)
	if err != nil {
		return contracts.ChangeImpactReply{}, fmt.Errorf("decode UC12 impact report: %w", err)
	}
	expectedState := "completeReported"
	if report.Incomplete {
		expectedState = "partialReported"
	}
	if snapshot.State != expectedState {
		return contracts.ChangeImpactReply{}, fmt.Errorf("UC12 lifecycle state %q does not match its impact report", snapshot.State)
	}
	return contracts.ChangeImpactReply{
		Direct: report.Direct, Downstream: report.Downstream, UnresolvedTargets: report.UnresolvedTargets,
		UnresolvedRelations: report.UnresolvedRelations, Incomplete: report.Incomplete,
	}, nil
}

func impactEvidenceExchangeMatches(invocationID string, request, response *brokercontracts.EvidenceExchange) bool {
	return request != nil && response != nil && request.InvocationId == invocationID &&
		strings.TrimSpace(request.RequestId) != "" && *request == *response
}

func appendImpactGap(values []string, gap string) []string {
	gap = strings.TrimSpace(gap)
	if gap == "" || slices.Contains(values, gap) {
		return values
	}
	return append(values, gap)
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
