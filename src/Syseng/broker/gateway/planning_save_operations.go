package gateway

import (
	"context"
	"crypto/rand"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type planningSaveOperation struct {
	expected     brokercontracts.PlanningSaveExchange
	activeID     string
	completed    brokercontracts.RequestEvidence
	checkpoint   *brokercontracts.PlanningSaveCheckpoint
	storeReceipt *brokercontracts.StoreReceipt
	previous     *brokercontracts.PlanningSaveExchange
}

func (gateway *OperationGateway) continueRetainedPlanning(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning) (contracts.PlanningReply, error) {
	read := &brokercontracts.RecordSelection{Caller: caller, RequestId: &request.RequestId}
	current, open, err := gateway.readRecords(ctx, read)
	if err != nil {
		return contracts.PlanningReply{}, err
	}
	if !open || current == nil || current.Blocker != nil {
		return contracts.PlanningReply{}, errors.New("planning continuation is unavailable")
	}
	var appliedFailure *brokercontracts.PlanningSaveExchange
	if current.PlanningSaveRead != nil && current.PlanningSaveRead.CurrentCheckpoint != nil {
		reply, settled, err := gateway.readFencedPlanningContinuation(ctx, caller, request, current.Planning, current.PlanningSaveRead.CurrentCheckpoint)
		if err != nil || settled {
			return reply, err
		}
		appliedFailure = &current.PlanningSaveRead.CurrentCheckpoint.Original
	}
	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId: rand.Text(),
		Caller:       caller,
		Request:      request,
	}
	if current.Planning == nil {
		if err := gateway.sendReceiptBoundPlanningDispatch(ctx, dispatch, nil); err != nil {
			return contracts.PlanningReply{}, err
		}
		return gateway.receivePlanningReply(ctx, request.RequestId)
	}
	active := current.Planning
	if !gateway.SolePlanningOwner {
		return contracts.PlanningReply{}, errors.New("the local Planning owner is not established")
	}
	if active.CallerId != caller.PrincipalId || active.RequestId != request.RequestId || active.Closed ||
		active.Plan == nil || len(active.UnresolvedSelections) != 0 || len(request.Corrections) != 0 {
		return contracts.PlanningReply{}, errors.New("the authenticated request has no available retained save")
	}
	if gateway.Records.Update == nil || gateway.Records.Commit == nil || gateway.Plans.RecordUpdate == nil ||
		gateway.Plans.CommitReceipt == nil || gateway.Plans.RecordSelection == nil || gateway.Plans.ProjectRecords == nil {
		return contracts.PlanningReply{}, errors.New("governed planning record ports are incomplete")
	}
	operation, err := newPlanningSaveOperation(dispatch, *active)
	if err != nil {
		return contracts.PlanningReply{}, err
	}
	operation.previous = appliedFailure
	admission := &brokercontracts.PlanningAdmissionProof{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "admission"},
		Caller:   dispatch.Caller, OwnerIdentity: operation.activeID, RequestIdentity: request.RequestId,
	}
	if err := gateway.sendReceiptBoundPlanningDispatch(ctx, dispatch, admission); err != nil {
		return contracts.PlanningReply{}, err
	}
	return gateway.awaitGovernedPlanningSave(ctx, operation)
}

func newPlanningSaveOperation(dispatch brokercontracts.WorkflowDispatch, active brokercontracts.RequestEvidence) (*planningSaveOperation, error) {
	activeID, err := brokercontracts.PlanningSavePayloadIdentity(dispatch.Caller, nil, active)
	if err != nil {
		return nil, err
	}
	completed := active
	completed.Closed = true
	payload, err := brokercontracts.PlanningSavePayloadIdentity(dispatch.Caller, nil, completed)
	if err != nil {
		return nil, err
	}
	return &planningSaveOperation{
		activeID: activeID, completed: completed,
		expected: brokercontracts.PlanningSaveExchange{
			Exchange: brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "save"},
			Caller:   dispatch.Caller, EffectId: dispatch.InvocationId, PlanningRequestId: active.RequestId, PayloadId: payload,
		},
	}, nil
}

func (gateway *OperationGateway) sendReceiptBoundPlanningDispatch(ctx context.Context, dispatch brokercontracts.WorkflowDispatch, proof *brokercontracts.PlanningAdmissionProof) error {
	if gateway.Plans.PlanningAdmission == nil {
		return errors.New("planning admission port is unavailable")
	}
	if err := sendPlanningDispatch(ctx, gateway.Plans.Dispatch, dispatch); err != nil {
		return err
	}
	gateway.planningPending = true
	gateway.planningAdmissionPending = true
	gateway.planningReceiptFlow = true
	if err := sendPlanningValue(ctx, gateway.Plans.PlanningAdmission, proof); err != nil {
		return err
	}
	gateway.planningAdmissionPending = false
	return nil
}

func sendPlanningValue[T any](ctx context.Context, ch chan<- T, value T) (err error) {
	if ch == nil {
		return errors.New("governed planning port is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			err = errors.New("governed planning port is closed")
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case ch <- value:
		return nil
	}
}
