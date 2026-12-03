package gateway

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type OperationGateway struct {
	Records       brokercontracts.ProjectRecordsPortPeer
	ToolAvailable func(context.Context, string) (bool, error)
	// BindAgentCall derives the catalog operation and fingerprint from the typed request.
	BindAgentCall func(contracts.AgentCall) (operation, fingerprint string, err error)

	admissionOnce sync.Once
	admission     chan struct{}
	policyPending bool
}

// HandleAttempt uses a single-invocation host port paired by trusted broker routing.
func (gateway *OperationGateway) HandleAttempt(
	ctx context.Context,
	host contracts.HostObservationPort,
	dispatch contracts.AgentDispatch,
	effects modelvalue.List[gatewaycontracts.ProposedEffect],
) error {
	if ctx == nil {
		return errors.New("context is nil")
	}
	if gateway == nil {
		return errors.New("operation gateway is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	observed, ok, err := receiveAttempt(ctx, host.Observed)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("host observation is unavailable")
	}
	gateway.admissionOnce.Do(func() { gateway.admission = make(chan struct{}, 1) })
	select {
	case <-ctx.Done():
		return ctx.Err()
	case gateway.admission <- struct{}{}:
	}
	defer func() { <-gateway.admission }()
	if err := ctx.Err(); err != nil {
		return err
	}
	conditions := gatewaycontracts.AttemptConditions{
		AttemptId: observed.AttemptId,
		Operation: observed.Operation,
		Route:     observed.ActualRoute,
	}
	if gateway.matchesObservedAttempt(dispatch, observed) {
		policy, found, err := gateway.readPolicy(ctx, dispatch.Attempt)
		if err != nil {
			return err
		}
		if found {
			available := false
			if gateway.ToolAvailable != nil {
				available, err = gateway.ToolAvailable(ctx, policy.RequiredTool)
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if err != nil {
					available = false
				}
			}
			conditions.Workflow = policy.Workflow
			conditions.Step = policy.Step
			conditions.RequiredTool = policy.RequiredTool
			conditions.RequiredStep = policy.RequiredStep
			conditions.ToolAvailable = available
			conditions.StepPermits = policy.StepPermits
		}
	}

	admission, err := modelvalue.FromGo(conditions)
	if err != nil {
		return fmt.Errorf("bind UC15 admission: %w", err)
	}
	proposedEffects, err := modelvalue.FromGo(effects)
	if err != nil {
		return fmt.Errorf("bind UC15 effects: %w", err)
	}
	lifecycle, err := NewOperationAttempt(modelvalue.Slots{
		"admission":       admission,
		"proposedEffects": proposedEffects,
	}, nil)
	if err != nil {
		return fmt.Errorf("create UC15 attempt lifecycle: %w", err)
	}
	snapshot, err := lifecycle.Start(ctx)
	if err != nil {
		return fmt.Errorf("run UC15 attempt lifecycle: %w", err)
	}
	replyTo, err := modelvalue.ToGo[string](snapshot.Slots["replyTo"], nil)
	if err != nil {
		return fmt.Errorf("read UC15 report attempt: %w", err)
	}
	decision, err := modelvalue.ToGo[string](snapshot.Slots["decision"], nil)
	if err != nil {
		return fmt.Errorf("read UC15 decision: %w", err)
	}
	effectOutcomes, err := modelvalue.ToGo[modelvalue.List[string]](snapshot.Slots["effectOutcomes"], nil)
	if err != nil {
		return fmt.Errorf("read UC15 effect outcomes: %w", err)
	}
	if replyTo != observed.AttemptId {
		return errors.New("UC15 lifecycle report does not match observed attempt")
	}
	return sendAttemptReport(ctx, host.Report, contracts.AttemptReport{
		AttemptId:      replyTo,
		Decision:       decision,
		EffectOutcomes: effectOutcomes,
	})
}

func (gateway *OperationGateway) readPolicy(
	ctx context.Context,
	attempt contracts.AgentAttempt,
) (*brokercontracts.StoredAttemptPolicy, bool, error) {
	if gateway.Records.Selection == nil || gateway.Records.Records == nil {
		return nil, false, nil
	}
	// A sent selection still owns its response when its caller cancels.
	if gateway.policyPending {
		select {
		case <-ctx.Done():
			return nil, false, ctx.Err()
		case _, ok := <-gateway.Records.Records:
			gateway.policyPending = false
			if !ok {
				return nil, false, nil
			}
		}
	}
	request := &brokercontracts.RecordSelection{Caller: attempt.Caller, Attempt: &attempt}
	sent, err := sendPolicySelection(ctx, gateway.Records.Selection, request)
	if err != nil || !sent {
		return nil, false, err
	}
	gateway.policyPending = true
	var result *brokercontracts.ProjectRecordsResult
	var ok bool
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	case result, ok = <-gateway.Records.Records:
		gateway.policyPending = false
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	if !ok || result == nil || result.Blocker != nil || result.Policy == nil {
		return nil, false, nil
	}
	policy := result.Policy
	if policy.ProjectId != attempt.Caller.ProjectId || policy.AttemptId != attempt.AttemptId ||
		policy.Operation != attempt.Operation || policy.PolicyRevision == "" || policy.Workflow == "" ||
		policy.Step == "" || policy.RequiredTool == "" || policy.RequiredStep == "" {
		return nil, false, nil
	}
	return policy, true, nil
}

func sendPolicySelection(ctx context.Context, port chan<- *brokercontracts.RecordSelection, selection *brokercontracts.RecordSelection) (sent bool, err error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	// The records peer may close its selection channel during teardown.
	defer func() {
		if recover() != nil {
			sent, err = false, ctx.Err()
		}
	}()
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case port <- selection:
		return true, nil
	}
}

func (gateway *OperationGateway) matchesObservedAttempt(dispatch contracts.AgentDispatch, observed contracts.AgentAttempt) bool {
	attempt := dispatch.Attempt
	if gateway.BindAgentCall == nil || !validAgentCall(dispatch.Request) || attempt.Caller.Role != contracts.CallerRoleAgent ||
		observed.Caller.Role != contracts.CallerRoleAgent || attempt.AttemptId == "" ||
		attempt.Operation == "" || attempt.ActualRoute == "" || attempt.ProfileId == "" ||
		attempt.RequestFingerprint == nil || *attempt.RequestFingerprint == "" ||
		observed.AttemptId == "" || observed.Operation == "" || observed.ActualRoute == "" ||
		observed.ProfileId == "" || observed.RequestFingerprint == nil || *observed.RequestFingerprint == "" {
		return false
	}
	matched := attempt.AttemptId == observed.AttemptId &&
		attempt.Caller.ProjectId == observed.Caller.ProjectId &&
		attempt.Caller.PrincipalId == observed.Caller.PrincipalId &&
		attempt.ProfileId == observed.ProfileId &&
		attempt.Operation == observed.Operation &&
		attempt.ActualRoute == observed.ActualRoute &&
		*attempt.RequestFingerprint == *observed.RequestFingerprint
	if !matched {
		return false
	}
	operation, fingerprint, err := gateway.BindAgentCall(dispatch.Request)
	return err == nil && operation == observed.Operation && fingerprint == *observed.RequestFingerprint
}

func validAgentCall(call contracts.AgentCall) bool {
	if call == nil {
		return false
	}
	value := reflect.ValueOf(call)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if value.IsNil() {
			return false
		}
	}
	return call.ModelType() != ""
}

func receiveAttempt(ctx context.Context, port <-chan contracts.AgentAttempt) (contracts.AgentAttempt, bool, error) {
	if port == nil {
		return contracts.AgentAttempt{}, false, nil
	}
	select {
	case <-ctx.Done():
		return contracts.AgentAttempt{}, false, ctx.Err()
	case observed, ok := <-port:
		if !ok {
			return contracts.AgentAttempt{}, false, nil
		}
		return observed, true, nil
	}
}

func sendAttemptReport(ctx context.Context, port chan<- contracts.AttemptReport, report contracts.AttemptReport) (err error) {
	if port == nil {
		return errors.New("host observation report port is incomplete")
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = errors.New("host observation report channel is closed")
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- report:
		return nil
	}
}
