package gateway

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// EarlySimulationProviders are trusted owner ports for the opt-in early
// service. A missing current agreement refuses admission; a missing Model
// runner produces unavailable launch and terminal evidence.
type EarlySimulationProviders struct {
	CurrentAgreement func(context.Context, contracts.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01ScenarioAgreementRecord, error)
	LaunchFence      EarlySimulationLaunchFence
	ModelRunner      func(context.Context, brokercontracts.ModelEvidencePort) error
}

// EarlySimulationLaunchFence holds the fresh Design Control and Records
// agreement checks and the one-use entry mark across the provider effect.
type EarlySimulationLaunchFence func(context.Context, brokercontracts.WorkflowDispatch, brokercontracts.UC01EarlyTarget, brokercontracts.UC01AcceptedEarlyScenario, func(context.Context, *brokercontracts.UC01ScenarioAgreementRecord) error) error

// EarlySimulationLaunchDenied is a verified denial before the runner effect.
type EarlySimulationLaunchDenied struct{ Reason string }

func (denied *EarlySimulationLaunchDenied) Error() string {
	if denied == nil || strings.TrimSpace(denied.Reason) == "" {
		return "early simulation launch was denied by current agreement"
	}
	return denied.Reason
}

type earlySimulationGatewaySession struct {
	dispatch             brokercontracts.WorkflowDispatch
	target               brokercontracts.UC01EarlyTarget
	project              string
	providers            EarlySimulationProviders
	accepted             *brokercontracts.UC01AcceptedEarlyScenario
	selected             *brokercontracts.UC01EarlySelection
	run                  *brokercontracts.UC01EarlyStart
	launchFenceAttempted bool
	launchAttempted      bool
	model                *earlyModelEvidenceSession
	seen                 map[string]struct{}
	providerIDs          map[string]struct{}
}

func newEarlySimulationGatewaySession(dispatch brokercontracts.WorkflowDispatch, target brokercontracts.UC01EarlyTarget, project string, providers EarlySimulationProviders) *earlySimulationGatewaySession {
	return &earlySimulationGatewaySession{
		dispatch: dispatch, target: target, project: project, providers: providers,
		seen: make(map[string]struct{}), providerIDs: make(map[string]struct{}),
	}
}

func (session *earlySimulationGatewaySession) handle(ctx context.Context, call *brokercontracts.EarlySimulationCall) *brokercontracts.EarlySimulationReceipt {
	receipt := &brokercontracts.EarlySimulationReceipt{}
	if call == nil {
		return receipt
	}
	receipt.Exchange = call.Exchange
	if call.Exchange.InvocationId != session.dispatch.InvocationId || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return receipt
	}
	if _, used := session.seen[call.Exchange.RequestId]; used {
		return receipt
	}
	if !oneEarlySimulationOperation(*call) {
		return receipt
	}
	session.seen[call.Exchange.RequestId] = struct{}{}
	switch {
	case call.Admission != nil:
		receipt.Admission = session.admit(ctx, *call.Admission)
	case call.Launch != nil:
		receipt.Launch = session.launch(ctx, call.Exchange, *call.Launch)
	case call.TerminalLookup != nil:
		receipt.TerminalLookup = session.observe(ctx, call.Exchange, call.TerminalLookup.Run)
	}
	return receipt
}

func (session *earlySimulationGatewaySession) admit(ctx context.Context, admission brokercontracts.EarlySimulationAdmission) *brokercontracts.EarlySimulationAdmissionReceipt {
	receipt := &brokercontracts.EarlySimulationAdmissionReceipt{}
	if session.accepted != nil || admission.Selected.Target != session.target || admission.Intent.Target != session.target ||
		admission.Intent.Requester != brokercontracts.UC01ActorEngineer || admission.Intent.ExplicitlyRequested == nil || !*admission.Intent.ExplicitlyRequested ||
		admission.Intent.AuthenticatedAndAuthorized == nil || !*admission.Intent.AuthenticatedAndAuthorized || admission.AtSelection == nil ||
		admission.Selected.Scenario == nil || admission.Selected.Scenario.ScenarioName != session.target.ScenarioId {
		return receipt
	}
	caller := session.dispatch.Caller
	if caller.Role != contracts.CallerRoleEngineer || caller.ProjectId != session.project || strings.TrimSpace(caller.PrincipalId) == "" || session.providers.CurrentAgreement == nil {
		return receipt
	}
	record, err := session.providers.CurrentAgreement(ctx, caller, session.target)
	if err != nil || record == nil || record.RetiredBy != nil || record.Accepted == nil ||
		record.Accepted.Verified.Terms.Base.Scope.ProjectId != caller.ProjectId ||
		!earlyValueEqual(reflect.ValueOf(record.Accepted), reflect.ValueOf(admission.AtSelection)) || !validGatewayEarlyAgreement(session.target, admission.Selected, record.Accepted) {
		return receipt
	}
	accepted := *record.Accepted
	selected := admission.Selected
	session.accepted = &accepted
	session.selected = &selected
	target := session.target
	receipt.Admitted = &target
	return receipt
}

func (session *earlySimulationGatewaySession) launch(ctx context.Context, exchange brokercontracts.EvidenceExchange, launch brokercontracts.EarlySimulationLaunch) *brokercontracts.EarlySimulationLaunchReceipt {
	receipt := &brokercontracts.EarlySimulationLaunchReceipt{}
	if session.accepted == nil || session.selected == nil || session.launchFenceAttempted || session.launchAttempted || session.run != nil || launch.Admitted != session.target ||
		!earlyValueEqual(reflect.ValueOf(launch.Selected), reflect.ValueOf(*session.selected)) {
		reason := "early simulation launch does not match current agreement admission"
		receipt.Diagnostic = &reason
		return receipt
	}
	if session.providers.LaunchFence == nil {
		reason := "protected current agreement launch fence is unavailable"
		receipt.Diagnostic = &reason
		return receipt
	}
	if session.providers.ModelRunner == nil {
		reason := "qualified early simulation model runner is unavailable"
		receipt.Diagnostic = &reason
		return receipt
	}
	// The fence check itself cannot be replayed with a fresh owner exchange.
	session.launchFenceAttempted = true
	var observed *brokercontracts.UC01EarlyStart
	useCalled := false
	fenceErr := session.providers.LaunchFence(ctx, session.dispatch, session.target, *session.accepted, func(fenceCtx context.Context, current *brokercontracts.UC01ScenarioAgreementRecord) error {
		if useCalled {
			return errors.New("early launch fence attempted more than one provider effect")
		}
		useCalled = true
		if fenceCtx == nil || fenceCtx.Err() != nil || current == nil || current.RetiredBy != nil || current.Accepted == nil ||
			!earlyValueEqual(reflect.ValueOf(current.Accepted), reflect.ValueOf(session.accepted)) ||
			!validGatewayEarlyAgreement(session.target, *session.selected, current.Accepted) {
			return &EarlySimulationLaunchDenied{Reason: "current scenario agreement changed or became unavailable before early launch"}
		}
		if session.launchAttempted {
			return errors.New("early simulation entry was already consumed")
		}
		// The one-use entry mark is made inside the protected fence and before
		// crossing the ModelAdapter provider boundary.
		session.launchAttempted = true
		agreement := current.Accepted.Verified
		base := agreement.Terms.Base
		if session.model == nil {
			session.model = newEarlyModelEvidenceSession(fenceCtx, session.providers.ModelRunner)
		}
		providerExchange, err := session.nextProviderExchange(exchange)
		if err != nil {
			return err
		}
		request := brokercontracts.EarlySimulationRunnerLaunch{
			Target: session.target, AgreedScenario: agreement.Terms.Request, ExecutableScenario: &agreement,
		}
		call := brokercontracts.ModelEvidenceCall{
			Scope: base.Scope, ModelEntry: base.ModelEntry, Operation: brokercontracts.ModelEvidenceOperationLaunchEarlySimulation,
			Exchange: &providerExchange, EarlySimulationLaunch: &request,
		}
		if !validGatewayRunnerRequest(session.target, current.Accepted, call) {
			return errors.New("gateway early launch payload does not match the fenced agreement")
		}
		result, err := session.model.exchange(fenceCtx, call)
		if err != nil {
			return err
		}
		if result.Scope != base.Scope || result.Exchange == nil || *result.Exchange != providerExchange || result.Blocker != nil ||
			result.EarlySimulationStart == nil || result.EarlySimulationTerminal != nil ||
			!validGatewayEarlyStart(session.target, base, agreement, *result.EarlySimulationStart) {
			reason := "independent ModelAdapter evidence did not establish the matching early start"
			if result.Blocker != nil && strings.TrimSpace(*result.Blocker) != "" {
				reason = *result.Blocker
			}
			return errors.New(reason)
		}
		copy := result.EarlySimulationStart.Run
		observed = &copy
		return nil
	})
	if fenceErr != nil {
		var denied *EarlySimulationLaunchDenied
		if errors.As(fenceErr, &denied) {
			receipt.ObservedRefusal = &brokercontracts.UC01EarlyRefusal{Target: session.target}
			return receipt
		}
		reason := fenceErr.Error()
		receipt.Diagnostic = &reason
		return receipt
	}
	if !useCalled || observed == nil {
		reason := "protected launch fence returned without independently observed start evidence"
		receipt.Diagnostic = &reason
		return receipt
	}
	retained := *observed
	projected := *observed
	session.run = &retained
	receipt.ObservedStart = &projected
	return receipt
}

func (session *earlySimulationGatewaySession) observe(ctx context.Context, exchange brokercontracts.EvidenceExchange, run brokercontracts.UC01EarlyStart) *brokercontracts.EarlySimulationTerminalReceipt {
	receipt := &brokercontracts.EarlySimulationTerminalReceipt{}
	if session.accepted == nil || session.run == nil || *session.run != run || run.Target != session.target ||
		session.providers.ModelRunner == nil || session.model == nil {
		return receipt
	}
	agreement := session.accepted.Verified
	base := agreement.Terms.Base
	providerExchange, err := session.nextProviderExchange(exchange)
	if err != nil {
		return receipt
	}
	runCopy := run
	call := brokercontracts.ModelEvidenceCall{
		Scope: base.Scope, ModelEntry: base.ModelEntry, Operation: brokercontracts.ModelEvidenceOperationObserveEarlySimulation,
		Exchange: &providerExchange, EarlySimulationRun: &runCopy,
	}
	result, err := session.model.exchange(ctx, call)
	if err != nil || result.Scope != base.Scope || result.Exchange == nil || *result.Exchange != providerExchange || result.Blocker != nil ||
		result.EarlySimulationStart != nil || result.EarlySimulationTerminal == nil || result.EarlySimulationTerminal.Run != run {
		return receipt
	}
	terminal := *result.EarlySimulationTerminal
	receipt.Terminal = &terminal
	return receipt
}

func (session *earlySimulationGatewaySession) nextProviderExchange(owner brokercontracts.EvidenceExchange) (brokercontracts.EvidenceExchange, error) {
	for {
		requestID, err := newEngineerInvocationID()
		if err != nil {
			return brokercontracts.EvidenceExchange{}, err
		}
		if requestID == owner.RequestId {
			continue
		}
		if _, used := session.providerIDs[requestID]; used {
			continue
		}
		session.providerIDs[requestID] = struct{}{}
		return brokercontracts.EvidenceExchange{InvocationId: session.dispatch.InvocationId, RequestId: requestID}, nil
	}
}

func validGatewayRunnerRequest(target brokercontracts.UC01EarlyTarget, accepted *brokercontracts.UC01AcceptedEarlyScenario, call brokercontracts.ModelEvidenceCall) bool {
	if accepted == nil || call.Operation != brokercontracts.ModelEvidenceOperationLaunchEarlySimulation || call.EarlySimulationLaunch == nil || call.Exchange == nil {
		return false
	}
	launch := call.EarlySimulationLaunch
	return launch.Target == target && launch.AgreedScenario == accepted.Verified.Terms.Request &&
		reflect.DeepEqual(launch.ExecutableScenario, &accepted.Verified) && call.Scope == accepted.Verified.Terms.Base.Scope &&
		call.ModelEntry == accepted.Verified.Terms.Base.ModelEntry
}

func (session *earlySimulationGatewaySession) close() {
	if session.model != nil {
		session.model.close()
		session.model = nil
	}
}

func validGatewayEarlyAgreement(target brokercontracts.UC01EarlyTarget, selected brokercontracts.UC01EarlySelection, accepted *brokercontracts.UC01AcceptedEarlyScenario) bool {
	if accepted == nil || selected.Target != target || selected.Scenario == nil ||
		accepted.Verified.Revision != target.Revision || accepted.Verified.Terms.Request.ScenarioName != target.ScenarioId ||
		!reflect.DeepEqual(accepted.ReviewedScenario.Terms, accepted.Verified.Terms) ||
		!reflect.DeepEqual(*selected.Scenario, accepted.Verified.Terms.Request) {
		return false
	}
	return strings.TrimSpace(accepted.Verified.Terms.Base.Scope.ProjectId) != "" &&
		strings.TrimSpace(accepted.Verified.Terms.Base.Scope.SnapshotId) != "" &&
		strings.TrimSpace(accepted.Verified.Terms.Base.ModelEntry) != ""
}

func validGatewayEarlyStart(target brokercontracts.UC01EarlyTarget, base brokercontracts.BoundModelSelection, agreement brokercontracts.UC01VerifiedEarlyScenario, observed brokercontracts.EarlySimulationRunnerStart) bool {
	return observed.Run.Target == target && strings.TrimSpace(observed.Run.RunId) != "" && observed.Model == base &&
		reflect.DeepEqual(observed.ObservedClosure, &agreement)
}

func oneEarlySimulationOperation(call brokercontracts.EarlySimulationCall) bool {
	count := 0
	if call.Admission != nil {
		count++
	}
	if call.Launch != nil {
		count++
	}
	if call.TerminalLookup != nil {
		count++
	}
	return count == 1
}

// Generated workflow values can normalize an empty list to an empty slice.
// Compare all fields while treating nil and empty collections as equivalent.
func earlyValueEqual(left, right reflect.Value) bool {
	if !left.IsValid() || !right.IsValid() {
		return left.IsValid() == right.IsValid()
	}
	if left.Type() != right.Type() {
		return false
	}
	switch left.Kind() {
	case reflect.Interface, reflect.Pointer:
		if left.IsNil() || right.IsNil() {
			return left.IsNil() == right.IsNil()
		}
		return earlyValueEqual(left.Elem(), right.Elem())
	case reflect.Slice, reflect.Array:
		if left.Len() != right.Len() {
			return false
		}
		for index := 0; index < left.Len(); index++ {
			if !earlyValueEqual(left.Index(index), right.Index(index)) {
				return false
			}
		}
		return true
	case reflect.Map:
		if left.Len() != right.Len() {
			return false
		}
		iter := left.MapRange()
		for iter.Next() {
			other := right.MapIndex(iter.Key())
			if !other.IsValid() || !earlyValueEqual(iter.Value(), other) {
				return false
			}
		}
		return true
	case reflect.Struct:
		for index := 0; index < left.NumField(); index++ {
			if !earlyValueEqual(left.Field(index), right.Field(index)) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(left.Interface(), right.Interface())
	}
}

type earlyModelEvidenceSession struct {
	requests chan brokercontracts.ModelEvidenceCall
	results  chan brokercontracts.ModelEvidenceResult
	done     chan struct{}
	runErr   error
	cancel   context.CancelFunc
	once     sync.Once
}

func newEarlyModelEvidenceSession(parent context.Context, runner func(context.Context, brokercontracts.ModelEvidencePort) error) *earlyModelEvidenceSession {
	ctx, cancel := context.WithCancel(parent)
	session := &earlyModelEvidenceSession{
		requests: make(chan brokercontracts.ModelEvidenceCall), results: make(chan brokercontracts.ModelEvidenceResult),
		done: make(chan struct{}), cancel: cancel,
	}
	go func() {
		session.runErr = runner(ctx, brokercontracts.ModelEvidencePort{Request: session.requests, Result: session.results})
		close(session.done)
	}()
	return session
}

func (session *earlyModelEvidenceSession) exchange(ctx context.Context, call brokercontracts.ModelEvidenceCall) (brokercontracts.ModelEvidenceResult, error) {
	if err := ctx.Err(); err != nil {
		return brokercontracts.ModelEvidenceResult{}, err
	}
	select {
	case <-ctx.Done():
		return brokercontracts.ModelEvidenceResult{}, ctx.Err()
	case <-session.done:
		return brokercontracts.ModelEvidenceResult{}, modelRunnerStopped(session.runErr)
	case session.requests <- call:
	}
	select {
	case <-ctx.Done():
		// The handoff is already in progress. Join the runner while the
		// caller still holds both launch guards.
		session.close()
		return brokercontracts.ModelEvidenceResult{}, ctx.Err()
	case result, ok := <-session.results:
		if !ok {
			return brokercontracts.ModelEvidenceResult{}, errors.New("ModelAdapter closed the early evidence result lane")
		}
		return result, nil
	case <-session.done:
		return brokercontracts.ModelEvidenceResult{}, modelRunnerStopped(session.runErr)
	}
}

func (session *earlyModelEvidenceSession) close() {
	session.once.Do(func() {
		close(session.requests)
		session.cancel()
		<-session.done
	})
}

func modelRunnerStopped(err error) error {
	if err != nil {
		return fmt.Errorf("ModelAdapter early evidence provider stopped: %w", err)
	}
	return errors.New("ModelAdapter early evidence provider stopped without a receipt")
}

func sendEarlySimulationReceipt(ctx context.Context, port chan<- *brokercontracts.EarlySimulationReceipt, receipt *brokercontracts.EarlySimulationReceipt) (err error) {
	if port == nil || receipt == nil {
		return errors.New("early simulation receipt port is incomplete")
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = errors.New("early simulation receipt port is closed")
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- receipt:
		return nil
	}
}
