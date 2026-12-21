package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) awaitGovernedPlanningSave(ctx context.Context, operation *planningSaveOperation) (contracts.PlanningReply, error) {
	for {
		select {
		case <-ctx.Done():
			return contracts.PlanningReply{}, ctx.Err()
		case selection, ok := <-gateway.Plans.RecordSelection:
			if !ok {
				return contracts.PlanningReply{}, errors.New("planning record selection port is closed")
			}
			gateway.planningOwnerResponse = planningOwnerNeedsRecords
			result, err := gateway.readAuthenticatedSaveCandidate(ctx, operation, selection)
			if err != nil {
				return contracts.PlanningReply{}, err
			}
			if err := gateway.sendPlanningRecordsResponse(ctx, result); err != nil {
				return contracts.PlanningReply{}, err
			}
		case update, ok := <-gateway.Plans.RecordUpdate:
			if !ok {
				return contracts.PlanningReply{}, errors.New("planning record update port is closed")
			}
			gateway.planningOwnerResponse = planningOwnerNeedsReceipt
			receipt, err := gateway.applyGovernedPlanningUpdate(ctx, operation, update)
			if err != nil {
				return contracts.PlanningReply{}, err
			}
			if err := gateway.sendPlanningCommitResponse(ctx, receipt); err != nil {
				return contracts.PlanningReply{}, err
			}
		case staged, ok := <-gateway.Plans.Staged:
			gateway.planningPending = false
			gateway.planningReceiptFlow = false
			if !ok || staged == nil || len(staged.Effects) != 0 {
				return contracts.PlanningReply{}, errors.New("planning owner did not stage a verified reply")
			}
			reply, err := operation.verifyReply(staged.Reply)
			if err != nil {
				return contracts.PlanningReply{}, err
			}
			// The recipient must not share mutable slices with the retained owner.
			wire, err := json.Marshal(reply)
			if err != nil {
				return contracts.PlanningReply{}, err
			}
			var detached contracts.PlanningReply
			if err := json.Unmarshal(wire, &detached); err != nil {
				return contracts.PlanningReply{}, err
			}
			if gateway.pendingPlanningDelivery == nil {
				gateway.pendingPlanningDelivery = make(map[planningReplyKey]*planningSaveOperation)
			}
			key := planningReplyKey{caller: operation.expected.Caller, request: reply.RequestId}
			gateway.pendingPlanningDelivery[key] = operation
			return detached, nil
		}
	}
}

func (gateway *OperationGateway) readAuthenticatedSaveCandidate(ctx context.Context, operation *planningSaveOperation, selection *brokercontracts.RecordSelection) (*brokercontracts.ProjectRecordsResult, error) {
	expected := operation.expected
	if selection == nil || selection.Caller != expected.Caller || selection.RequestId == nil ||
		*selection.RequestId != expected.PlanningRequestId || selection.ExaminationId != nil ||
		selection.Attempt != nil || selection.PlanningRead != nil || selection.PlanningSaveRead != nil {
		return nil, nil
	}
	result, err := gateway.readPlanningRequest(ctx, expected.Caller, expected.PlanningRequestId, expected.Exchange.InvocationId, "owner-record")
	if err != nil {
		return nil, err
	}
	if result.Planning == nil || result.Planning.Closed ||
		result.PlanningRead.AcceptedStateIdentity == nil || *result.PlanningRead.AcceptedStateIdentity != operation.activeID ||
		!equalCheckpointPin(result.PlanningRead.EstablishedPin, expected.PinnedRevisionKey) {
		return nil, nil
	}
	if result.PlanningSaveRead != nil && result.PlanningSaveRead.CurrentCheckpoint != nil {
		current := result.PlanningSaveRead.CurrentCheckpoint.Original
		if operation.previous == nil || !brokercontracts.SamePlanningSaveExchange(operation.previous.CurrentCheckpoint.Original, current) {
			return nil, nil
		}
		// Preflight already re-read and verified this prior application.
		result.PlanningSaveRead = nil
		if len(operation.previous.OwnerApplication.PendingRetries) != 0 {
			result.PlanningSaveRead = operation.previous
		}
	}
	return result, nil
}

func (gateway *OperationGateway) applyGovernedPlanningUpdate(ctx context.Context, operation *planningSaveOperation, update *brokercontracts.ProjectRecordUpdate) (*brokercontracts.StoreReceipt, error) {
	if update == nil || update.Caller != operation.expected.Caller ||
		update.Design != nil || update.PlanningRules != nil || update.Examination != nil || update.PlanningApplication != nil || update.PlanningPublication != nil {
		return nil, nil
	}
	if checkpoint := update.PlanningCheckpoint; checkpoint != nil {
		if operation.checkpoint != nil || update.Planning != nil || update.PlanningSave != nil ||
			checkpoint.PreviousCheckpointIdentity != nil || !operation.matchesRetryRemainder(checkpoint) ||
			!brokercontracts.SamePlanningSaveExchange(operation.expected, checkpoint.Original) || !operation.matchesCheckpointContext(checkpoint) {
			return nil, nil
		}
		id, err := brokercontracts.PlanningCheckpointIdentity(*checkpoint)
		if err != nil || id != checkpoint.CheckpointIdentity {
			return nil, nil
		}
		receipt, err := gateway.writePlanningRecords(ctx, update)
		if receipt != nil && receipt.Committed && receipt.Blocker == nil &&
			receipt.PlanningCheckpointIdentity != nil && *receipt.PlanningCheckpointIdentity == id {
			operation.checkpoint = checkpoint
			return receipt, err
		}
		return nil, err
	}

	if operation.checkpoint == nil || operation.storeReceipt != nil || update.PlanningSave == nil ||
		update.Planning == nil || !update.Planning.Closed ||
		!brokercontracts.SamePlanningSaveExchange(operation.expected, *update.PlanningSave) {
		return nil, nil
	}
	payload, err := brokercontracts.PlanningSavePayloadIdentity(update.Caller, operation.expected.PinnedRevisionKey, *update.Planning)
	if err != nil || payload != operation.expected.PayloadId {
		return nil, nil
	}
	// Reserve the one write before passing it to the authoritative store.
	operation.storeReceipt = &brokercontracts.StoreReceipt{}
	receipt, err := gateway.writePlanningRecords(ctx, update)
	if err != nil {
		return nil, err
	}
	if _, err := brokercontracts.VerifiedPlanningStoreOutcome(operation.expected, receipt); err != nil {
		return nil, nil
	}
	operation.storeReceipt = receipt
	return receipt, nil
}

func (operation *planningSaveOperation) matchesRetryRemainder(checkpoint *brokercontracts.PlanningSaveCheckpoint) bool {
	if operation.previous == nil || len(operation.previous.OwnerApplication.PendingRetries) == 0 {
		return len(checkpoint.Queued) == 0 && len(checkpoint.QueuedDispatches) == 0
	}
	previous := operation.previous.CurrentCheckpoint
	return slices.Equal(checkpoint.Queued, previous.Queued[1:]) &&
		slices.EqualFunc(checkpoint.QueuedDispatches, previous.QueuedDispatches[1:], func(left, right brokercontracts.RecordedQueuedPlanningDispatch) bool {
			return reflect.DeepEqual(left, right)
		})
}

func (gateway *OperationGateway) writePlanningRecords(ctx context.Context, update *brokercontracts.ProjectRecordUpdate) (*brokercontracts.StoreReceipt, error) {
	if gateway.planningCommitPending {
		if _, err := gateway.receivePlanningCommit(ctx); err != nil {
			return nil, err
		}
	}
	if gateway.recordsPending {
		open, err := gateway.discardPendingRecordRead(ctx)
		if err != nil {
			return nil, err
		}
		if !open {
			return nil, errors.New("project records result port is closed")
		}
	}
	if write, ok := ctx.Value(planningWriterKey{}).(planningWriter); ok {
		return write(ctx, update, nil)
	}
	if err := sendPlanningValue(ctx, gateway.Records.Update, update); err != nil {
		return nil, err
	}
	gateway.planningCommitPending = true
	return gateway.receivePlanningCommit(ctx)
}

func (gateway *OperationGateway) receivePlanningCommit(ctx context.Context) (*brokercontracts.StoreReceipt, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case receipt, ok := <-gateway.Records.Commit:
		gateway.planningCommitPending = false
		if !ok {
			return nil, errors.New("project records receipt port is closed")
		}
		return receipt, nil
	}
}

func (operation *planningSaveOperation) verifyReply(value contracts.WorkflowReply) (contracts.PlanningReply, error) {
	reply, ok := value.(contracts.PlanningReply)
	if !ok || reply.RequestId != operation.expected.PlanningRequestId {
		return contracts.PlanningReply{}, errors.New("planning reply does not match the original request")
	}
	outcome, err := brokercontracts.VerifiedPlanningStoreOutcome(operation.expected, operation.storeReceipt)
	if err != nil {
		return contracts.PlanningReply{}, err
	}
	if outcome == brokercontracts.PlanningStoreDispositionNotCommitted && reply.Outcome == "saveBlocker" &&
		reply.ReturnedPlan == nil && len(reply.Details) == 1 && reply.Details[0] == *operation.storeReceipt.Blocker {
		return reply, nil
	}
	if outcome == brokercontracts.PlanningStoreDispositionCommitted && reply.Outcome == "plan" && len(reply.Details) == 0 {
		record := operation.completed
		record.Plan = reply.ReturnedPlan
		id, err := brokercontracts.PlanningSavePayloadIdentity(operation.expected.Caller, operation.expected.PinnedRevisionKey, record)
		if err == nil && id == operation.expected.PayloadId {
			return reply, nil
		}
	}
	return contracts.PlanningReply{}, errors.New("planning reply does not match the verified store outcome")
}
