package gateway

import (
	"context"
	"errors"
	"fmt"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	"reflect"
	"sync"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type OperationGateway struct {
	PlanningInputs    planningInputStore
	Records           brokercontracts.ProjectRecordsPortPeer
	Plans             brokercontracts.WorkflowDispatchPortPeer
	ToolAvailable     func(context.Context, string) (bool, error)
	SolePlanningOwner bool
	PlanningRevision  planning.RevisionReader
	PlanningRules     planning.RuleReader
	planningInputs    map[planningReplyKey]planning.AcceptedInput
	// PlanningLifetime owns settlement after the authenticated caller has received its reply.
	PlanningLifetime context.Context
	// BindAgentCall derives the catalog operation and fingerprint from the typed request.
	BindAgentCall func(contracts.AgentCall) (operation, fingerprint string, err error)

	pendingEdits             sync.Map // editKey -> contracts.AgentAttempt, in flight or uncertain
	admissionOnce            sync.Once
	admission                chan struct{}
	recordsPending           bool
	planningPending          bool
	planningAdmissionPending bool
	planningReceiptFlow      bool
	planningOwnerResponse    planningOwnerResponse
	planningCommitPending    bool
	pendingPlanningDelivery  map[planningReplyKey]*planningSaveOperation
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
	// Release the shared records lane before delivering to a possibly stalled host.
	conditions, _, err := gateway.admitReplyConditions(ctx, observed, dispatch)
	if err != nil {
		return err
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
	request := &brokercontracts.RecordSelection{Caller: attempt.Caller, Attempt: &attempt}
	result, found, err := gateway.readRecords(ctx, request)
	if err != nil {
		return nil, false, err
	}
	if !found || result == nil || result.Blocker != nil || result.Policy == nil {
		return nil, false, nil
	}
	policy := result.Policy
	if !matchesAttemptPolicy(*policy, attempt) {
		return nil, false, nil
	}
	return policy, true, nil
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
