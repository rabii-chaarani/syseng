package gateway

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type planningSaveOperation struct {
	expected         brokercontracts.PlanningSaveExchange
	activeID         string
	completed        brokercontracts.RequestEvidence
	checkpoint       *brokercontracts.PlanningSaveCheckpoint
	storeReceipt     *brokercontracts.StoreReceipt
	previous         *brokercontracts.PlanningSaveReadReceipt
	waiting          map[string]chan contracts.PlanningReply
	application      *brokercontracts.PlanningSaveApplicationReceipt
	deliveryObserved bool
}

func (gateway *OperationGateway) continueRetainedPlanning(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning, staged **planningSaveOperation) (contracts.PlanningReply, error) {
	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId: rand.Text(),
		Caller:       caller,
		Request:      request,
	}
	current, err := gateway.readPlanningRequest(ctx, dispatch.Caller, request.RequestId, dispatch.InvocationId, "preflight-record")
	if err != nil {
		return contracts.PlanningReply{}, err
	}
	var appliedFailure *brokercontracts.PlanningSaveReadReceipt
	if current.PlanningSaveRead != nil && current.PlanningSaveRead.CurrentCheckpoint != nil {
		reply, priorFailure, err := gateway.readFencedPlanningContinuation(ctx, caller, request, current.PlanningSaveRead.CurrentCheckpoint)
		if err != nil || priorFailure == nil {
			return reply, err
		}
		appliedFailure = priorFailure
		if queued := priorFailure.CurrentCheckpoint.QueuedDispatches; len(priorFailure.OwnerApplication.PendingRetries) != 0 {
			if len(queued) != len(priorFailure.OwnerApplication.PendingRetries) {
				return contracts.PlanningReply{}, errors.New("the original Planning queue could not be verified")
			}
			head := queued[0]
			body, ok := head.Request.(contracts.ContinuePlanning)
			if !ok || head.Caller != caller || head.InvocationId != priorFailure.OwnerApplication.PendingRetries[0].InvocationId ||
				body.RequestId != request.RequestId || !slices.Equal(body.Corrections, request.Corrections) {
				return contracts.PlanningReply{}, errors.New("the request does not match the oldest durable Planning continuation")
			}
			dispatch.InvocationId = head.InvocationId
			dispatch.Request = body
		}
	}
	if current.Planning == nil {
		if err := gateway.sendReceiptBoundPlanningDispatch(ctx, dispatch, nil); err != nil {
			return contracts.PlanningReply{}, err
		}
		return gateway.receivePlanningReply(ctx, request.RequestId)
	}
	active := current.Planning
	if brokercontracts.PlanningAdmissionEnabled() && active.Closed && active.Plan == nil && current.PlanningRead.AcceptedPhase == brokercontracts.AcceptedPlanningReadPhaseClosed {
		return contracts.PlanningReply{RequestId: request.RequestId, Outcome: "refused"}, nil
	}
	if !gateway.SolePlanningOwner {
		return contracts.PlanningReply{}, errors.New("the local Planning owner is not established")
	}
	if brokercontracts.PlanningAdmissionEnabled() && active.Plan == nil && !active.Closed && current.PlanningRead.AcceptedStateIdentity != nil && *current.PlanningRead.AcceptedStateIdentity == *current.PlanningRead.PayloadIdentity {
		proof := brokercontracts.PlanningAdmissionProof{Caller: caller, Exchange: brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "admission"}, RequestIdentity: request.RequestId, OwnerIdentity: *current.PlanningRead.AcceptedStateIdentity}
		reply, _, err := gateway.planWithInputs(ctx, proof, request, active)
		return reply, err
	}
	if active.CallerId != caller.PrincipalId || active.RequestId != request.RequestId || active.Closed ||
		active.Plan == nil || len(active.UnresolvedSelections) != 0 || len(request.Corrections) != 0 {
		return contracts.PlanningReply{}, errors.New("the authenticated request has no available retained save")
	}
	if gateway.Records.Update == nil || gateway.Records.Commit == nil || gateway.Plans.RecordUpdate == nil ||
		gateway.Plans.CommitReceipt == nil || gateway.Plans.RecordSelection == nil || gateway.Plans.ProjectRecords == nil {
		return contracts.PlanningReply{}, errors.New("governed planning record ports are incomplete")
	}
	read := current.PlanningRead
	if read.AcceptedPhase != brokercontracts.AcceptedPlanningReadPhaseAwaitingSave || read.AcceptedStateIdentity == nil {
		return contracts.PlanningReply{}, errors.New("the retained save phase is not independently established")
	}
	operation, err := newPlanningSaveOperation(dispatch, *active, read.EstablishedPin)
	if err != nil {
		return contracts.PlanningReply{}, err
	}
	if operation.activeID != *read.AcceptedStateIdentity {
		return contracts.PlanningReply{}, errors.New("the retained record does not match its durable identity")
	}
	operation.previous = appliedFailure
	admission := &brokercontracts.PlanningAdmissionProof{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "admission"},
		Caller:   dispatch.Caller, OwnerIdentity: operation.activeID, RequestIdentity: request.RequestId,
	}
	if err := gateway.sendReceiptBoundPlanningDispatch(ctx, dispatch, admission); err != nil {
		return contracts.PlanningReply{}, err
	}
	reply, err := gateway.awaitGovernedPlanningSave(ctx, operation)
	if err == nil && staged != nil {
		*staged = operation
	}
	return reply, err
}

func newPlanningSaveOperation(dispatch brokercontracts.WorkflowDispatch, active brokercontracts.RequestEvidence, pin *string) (*planningSaveOperation, error) {
	activeID, err := brokercontracts.PlanningSavePayloadIdentity(dispatch.Caller, pin, active)
	if err != nil {
		return nil, err
	}
	completed := active
	completed.Closed = true
	payload, err := brokercontracts.PlanningSavePayloadIdentity(dispatch.Caller, pin, completed)
	if err != nil {
		return nil, err
	}
	return &planningSaveOperation{
		activeID: activeID, completed: completed,
		expected: brokercontracts.PlanningSaveExchange{
			Exchange: brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "save"},
			Caller:   dispatch.Caller, EffectId: dispatch.InvocationId, PlanningRequestId: active.RequestId, PayloadId: payload, PinnedRevisionKey: pin,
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
