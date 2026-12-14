package gateway

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"reflect"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func (gateway *OperationGateway) queuePlanningContinuation(ctx context.Context, operation *planningSaveOperation, request contracts.ContinuePlanning) (<-chan contracts.PlanningReply, error) {
	// Bind the original received body before holding it independently of the caller.
	wire, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	var original contracts.ContinuePlanning
	if err := json.Unmarshal(wire, &original); err != nil {
		return nil, err
	}
	// The compact owner message routes by the exact original effect, even
	// when another project uses the same request and principal IDs.
	id := operation.expected.EffectId + "/" + rand.Text()
	next := &brokercontracts.TrustedPlanningRetryRequest{
		InvocationId: id, RequestIdentity: request.RequestId,
		AuthenticatedCaller: operation.expected.Caller.PrincipalId, BoundToOwner: true,
	}
	if err := sendPlanningValue(ctx, gateway.Plans.PlanningRetrySubmission, next); err != nil {
		return nil, err
	}
	gateway.planningPending = true
	gateway.planningReceiptFlow = true
	if err := gateway.awaitPlanningQueueAppend(ctx, operation, *next, original); err != nil {
		return nil, err
	}
	if operation.waiting == nil {
		operation.waiting = make(map[string]chan contracts.PlanningReply)
	}
	result := make(chan contracts.PlanningReply, 1)
	operation.waiting[id] = result
	return result, nil
}

func (gateway *OperationGateway) awaitPlanningQueueAppend(ctx context.Context, operation *planningSaveOperation, next brokercontracts.TrustedPlanningRetryRequest, original contracts.ContinuePlanning) error {
	var stored *brokercontracts.PlanningSaveCheckpoint
	var rejected error
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case update, ok := <-gateway.Plans.RecordUpdate:
			if !ok {
				return errors.New("planning queue checkpoint port is closed")
			}
			gateway.planningOwnerResponse = planningOwnerNeedsReceipt
			var ack *brokercontracts.StoreReceipt
			if stored == nil {
				checkpoint, err := verifiedPlanningQueueAppend(operation, update, next, original)
				if err != nil {
					rejected = err
				} else {
					ack, err = gateway.writePlanningRecords(ctx, &brokercontracts.ProjectRecordUpdate{
						Caller: operation.expected.Caller, PlanningCheckpoint: checkpoint,
					})
					if err != nil {
						return err
					}
					if ack != nil && ack.Committed && ack.Blocker == nil && ack.PlanningCheckpointIdentity != nil &&
						*ack.PlanningCheckpointIdentity == checkpoint.CheckpointIdentity {
						stored = checkpoint
					} else {
						rejected = errors.New("Project Records did not acknowledge the current Planning queue checkpoint")
						ack = nil
					}
				}
			}
			if err := gateway.sendPlanningCommitResponse(ctx, ack); err != nil {
				return err
			}
		case staged, ok := <-gateway.Plans.Staged:
			gateway.planningPending = false
			gateway.planningReceiptFlow = false
			if !ok || staged == nil || staged.Reply != nil || len(staged.Effects) != 0 || stored == nil {
				if rejected != nil {
					return rejected
				}
				return errors.New("the original Planning continuation was not durably queued")
			}
			// Advance the live checkpoint only after SQLite and Planning both acknowledge it.
			operation.checkpoint = stored
			return nil
		}
	}
}

func verifiedPlanningQueueAppend(operation *planningSaveOperation, update *brokercontracts.ProjectRecordUpdate, next brokercontracts.TrustedPlanningRetryRequest, original contracts.ContinuePlanning) (*brokercontracts.PlanningSaveCheckpoint, error) {
	prior := operation.checkpoint
	if prior == nil || update == nil || update.Caller != operation.expected.Caller ||
		update.PlanningCheckpoint == nil || update.Planning != nil || update.PlanningApplication != nil ||
		update.PlanningSave != nil || update.Design != nil || update.Examination != nil || update.PlanningRules != nil || update.PlanningPublication != nil {
		return nil, errors.New("unexpected Planning queue update")
	}
	checkpoint := *update.PlanningCheckpoint
	queue := slices.Clone(prior.Queued)
	queue = append(queue, next)
	if !brokercontracts.SamePlanningSaveExchange(checkpoint.Original, operation.expected) ||
		checkpoint.PreviousCheckpointIdentity == nil || *checkpoint.PreviousCheckpointIdentity != prior.CheckpointIdentity ||
		!slices.Equal(queue, checkpoint.Queued) ||
		!samePlanningCheckpointOutsideQueue(prior.OwnerContextBase64, checkpoint.OwnerContextBase64, queue) {
		return nil, errors.New("Planning queue append replaced prior owner work")
	}
	checkpoint.QueuedDispatches = append(slices.Clone(prior.QueuedDispatches), brokercontracts.RecordedQueuedPlanningDispatch{
		InvocationId: next.InvocationId, Caller: operation.expected.Caller, Request: original,
	})
	identity, err := brokercontracts.PlanningCheckpointIdentity(checkpoint)
	if err != nil {
		return nil, err
	}
	checkpoint.CheckpointIdentity = identity
	return &checkpoint, nil
}

func samePlanningCheckpointOutsideQueue(previous, updated string, queue []brokercontracts.TrustedPlanningRetryRequest) bool {
	prior, err := brokercontracts.DecodePlanningOwnerContext(previous)
	if err != nil {
		return false
	}
	later, err := brokercontracts.DecodePlanningOwnerContext(updated)
	if err != nil {
		return false
	}
	observed, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]](later.Fields["queued"], nil)
	if err != nil || !slices.Equal(observed, queue) {
		return false
	}
	delete(prior.Fields, "queued")
	delete(later.Fields, "queued")
	return reflect.DeepEqual(prior, later)
}
