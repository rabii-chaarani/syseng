package gateway

import (
	"context"
	"errors"
	"path"
	"slices"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type engineerScenarioSession struct {
	caller      identity.AuthenticatedCaller
	invocation  string
	request     contracts.ScenarioRequest
	resolutions chan *contracts.ScenarioModelResolutionCall
	selections  chan *contracts.ModelSelectionResolutionResult
	requests    chan contracts.ModelEvidenceCall
	results     chan contracts.ModelEvidenceResult
	done        chan struct{}
	bound       *contracts.BoundModelSelection
	bindingID   string
	preparing   bool
	executed    bool
}

func openEngineerScenarioSession(ctx context.Context, caller identity.AuthenticatedCaller, invocation string, request contracts.ScenarioRequest, run func(context.Context, contracts.ModelEvidencePort) error) *engineerScenarioSession {
	request.SuppliedInputs = slices.Clone(request.SuppliedInputs)
	session := &engineerScenarioSession{
		caller: caller, invocation: invocation, request: request,
		resolutions: make(chan *contracts.ScenarioModelResolutionCall), selections: make(chan *contracts.ModelSelectionResolutionResult),
		requests: make(chan contracts.ModelEvidenceCall), results: make(chan contracts.ModelEvidenceResult), done: make(chan struct{}),
	}
	go func() {
		defer close(session.done)
		_ = run(ctx, contracts.ModelEvidencePort{
			ResolveExerciseModel: session.resolutions, ResolvedSelection: session.selections,
			Request: session.requests, Result: session.results,
		})
	}()
	return session
}

func (s *engineerScenarioSession) Prepare(ctx context.Context, request contracts.ScenarioRequest) (contracts.ScenarioPreparation, error) {
	if !s.matches(request) || s.preparing {
		return contracts.ScenarioPreparation{}, errors.New("UC08 preparation request is outside the admitted invocation")
	}
	s.preparing = true
	exchange := engineerExchange(s.invocation, "resolve-scenario-model")
	call := &contracts.ScenarioModelResolutionCall{Exchange: exchange, Caller: s.caller, ModelKey: s.request.ModelKey}
	resolved, err := engineerScenarioExchange(ctx, s.done, s.resolutions, s.selections, call)
	if err != nil {
		return contracts.ScenarioPreparation{}, err
	}
	switch bound, refused, err := s.resolveSelection(exchange, resolved); {
	case err != nil:
		return contracts.ScenarioPreparation{}, err
	case refused != nil:
		return *refused, nil
	default:
		s.bound = bound
	}
	result, err := s.providerOperation(ctx, "prepare-scenario", contracts.ModelEvidenceOperationPrepareExercise, nil)
	if err != nil {
		return contracts.ScenarioPreparation{}, err
	}
	if result.Blocker != nil || result.ScenarioPreparation == nil ||
		result.Observations != nil || result.ScenarioExecutionStatus != "" {
		return contracts.ScenarioPreparation{}, errors.New("UC08 provider did not establish a preparation receipt")
	}
	preparation := *result.ScenarioPreparation
	if preparation.Outcome == contracts.ScenarioPreparationOutcomeReady &&
		preparation.PreparedBindingId != nil && preparation.Reason == nil &&
		preparation.ResolvedScenario != nil && strings.TrimSpace(*preparation.ResolvedScenario) != "" {
		s.bindingID = *preparation.PreparedBindingId
	}
	return preparation, nil
}

func (s *engineerScenarioSession) Execute(ctx context.Context, request contracts.ScenarioRequest, bindingID string) (contracts.ModelEvidenceResult, error) {
	if s.executed || !s.matches(request) || s.bindingID != bindingID || strings.TrimSpace(bindingID) == "" {
		return contracts.ModelEvidenceResult{}, errors.New("UC08 execution is outside the authorized prepared effect")
	}
	s.executed = true
	result, err := s.providerOperation(ctx, "execute-scenario", contracts.ModelEvidenceOperationExercise, &bindingID)
	if err != nil {
		return contracts.ModelEvidenceResult{}, err
	}
	if result.ScenarioPreparation != nil {
		return contracts.ModelEvidenceResult{}, errors.New("UC08 execution returned a preparation variant")
	}
	return result, nil
}

func (s *engineerScenarioSession) matches(request contracts.ScenarioRequest) bool {
	return request.ModelKey == s.request.ModelKey && request.ScenarioKey == s.request.ScenarioKey &&
		slices.Equal(request.SuppliedInputs, s.request.SuppliedInputs)
}

func (s *engineerScenarioSession) resolveSelection(exchange contracts.EvidenceExchange, result *contracts.ModelSelectionResolutionResult) (*contracts.BoundModelSelection, *contracts.ScenarioPreparation, error) {
	if result == nil || result.Exchange != exchange {
		return nil, nil, errors.New("UC08 model resolution did not match the outstanding exchange")
	}
	if result.Bound != nil && result.ReadFailure == nil && result.Blocker == nil {
		bound := *result.Bound
		if bound.Scope.ProjectId == s.caller.ProjectId && strings.TrimSpace(bound.Scope.SnapshotId) != "" &&
			path.Clean(bound.ModelEntry) == bound.ModelEntry && !path.IsAbs(bound.ModelEntry) &&
			!strings.HasPrefix(bound.ModelEntry, "../") && !strings.Contains(bound.ModelEntry, "\\") &&
			strings.EqualFold(path.Ext(bound.ModelEntry), ".sysml") {
			return &bound, nil, nil
		}
	}
	if result.Bound == nil {
		var reason *string
		if result.ReadFailure != nil && result.Blocker == nil &&
			result.ReadFailure.Scope.ProjectId == s.caller.ProjectId && strings.TrimSpace(result.ReadFailure.Scope.SnapshotId) != "" {
			reason = &result.ReadFailure.Reason
		}
		if reason != nil && strings.TrimSpace(*reason) != "" {
			return nil, &contracts.ScenarioPreparation{Outcome: contracts.ScenarioPreparationOutcomeUnreadableModel, Reason: reason}, nil
		}
	}
	return nil, nil, errors.New("UC08 model resolution evidence is outside the established scope")
}

func (s *engineerScenarioSession) providerOperation(ctx context.Context, phase string, operation contracts.ModelEvidenceOperation, binding *string) (contracts.ModelEvidenceResult, error) {
	exchange := engineerExchange(s.invocation, phase)
	sent := exchange
	request := s.request
	request.SuppliedInputs = slices.Clone(request.SuppliedInputs)
	call := contracts.ModelEvidenceCall{
		Scope: s.bound.Scope, ModelEntry: s.bound.ModelEntry, Exchange: &sent, Scenario: &request,
		Operation: operation, PreparedBindingId: binding,
	}
	result, err := engineerScenarioExchange(ctx, s.done, s.requests, s.results, call)
	if err != nil {
		return contracts.ModelEvidenceResult{}, err
	}
	if result.Exchange == nil || *result.Exchange != exchange || result.Scope != s.bound.Scope || !scenarioEvidenceEnvelope(result) {
		return contracts.ModelEvidenceResult{}, errors.New("UC08 provider evidence did not match the authorized exchange")
	}
	return result, nil
}

func scenarioEvidenceEnvelope(result contracts.ModelEvidenceResult) bool {
	return result.DraftFingerprint == nil && result.Resolved == nil && result.SubmittedModel == nil &&
		len(result.Features) == 0 && result.FeatureLookupComplete == nil &&
		result.DesignReview == nil && result.Diagnostics == nil &&
		result.TraceSelection == nil && result.TraceActions == nil
}

func engineerScenarioExchange[Request, Reply any](ctx context.Context, done <-chan struct{}, requests chan<- Request, replies <-chan Reply, request Request) (result Reply, err error) {
	if err := ctx.Err(); err != nil {
		return result, err
	}
	select {
	case <-ctx.Done():
		return result, ctx.Err()
	case <-done:
		return result, errors.New("UC08 ModelAdapter session ended before its authorized request")
	case requests <- request:
	}
	select {
	case <-ctx.Done():
		return result, ctx.Err()
	case <-done:
		return result, errors.New("UC08 ModelAdapter session ended before its correlated receipt")
	case result, ok := <-replies:
		if !ok {
			return result, errors.New("UC08 ModelAdapter receipt lane closed")
		}
		return result, ctx.Err()
	}
}

func (s *engineerScenarioSession) MatchesInvocation(caller identity.AuthenticatedCaller, id string) bool {
	return s != nil && caller == s.caller && id == s.invocation
}
