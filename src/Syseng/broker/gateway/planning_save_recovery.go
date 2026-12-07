package gateway

import (
	"context"
	"crypto/rand"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) readFencedPlanningContinuation(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning, discovered *brokercontracts.PlanningSaveCheckpoint) (contracts.PlanningReply, *brokercontracts.PlanningSaveReadReceipt, error) {
	original := discovered.Original
	if original.Caller != caller || original.PlanningRequestId != request.RequestId || original.EffectId == "" {
		return contracts.PlanningReply{}, nil, errors.New("planning save fence does not match the authenticated request")
	}
	snapshot, err := gateway.readOriginalPlanningEffect(ctx, original)
	if err != nil {
		return contracts.PlanningReply{}, nil, err
	}
	actual := snapshot.PlanningSaveRead
	if actual.OriginalReceipt == nil && actual.OwnerApplication == nil && gateway.SolePlanningOwner {
		// The previous owner cannot issue this write after the exclusive owner
		// handover. The store retires the original transaction atomically.
		receipt, err := gateway.writePlanningRecords(ctx, &brokercontracts.ProjectRecordUpdate{
			Caller: caller, PlanningSave: &original,
		})
		if err != nil {
			return contracts.PlanningReply{}, nil, err
		}
		if disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(original, receipt); err != nil ||
			disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
			return contracts.PlanningReply{}, nil, errors.New("planning save outcome remains unresolved")
		}
		snapshot, err = gateway.readOriginalPlanningEffect(ctx, original)
		if err != nil {
			return contracts.PlanningReply{}, nil, err
		}
		actual = snapshot.PlanningSaveRead
	}
	record := snapshot.Planning
	checkpoint := actual.CurrentCheckpoint.CheckpointIdentity
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(original, actual.OriginalReceipt)
	if err != nil {
		return contracts.PlanningReply{}, nil, errors.New("planning save outcome remains unresolved")
	}
	if disposition == brokercontracts.PlanningStoreDispositionCommitted {
		if _, err := brokercontracts.VerifiedPlanningPublication(original, actual.OriginalReceipt, record, actual.RetainedPublication); err != nil {
			return contracts.PlanningReply{}, nil, errors.New("the original planning save remains fenced pending independently observed publication")
		}
	} else if actual.RetainedPublication != nil {
		return contracts.PlanningReply{}, nil, errors.New("the original planning non-commit conflicts with retained publication")
	}
	if actual.OwnerApplication == nil {
		reply, err := gateway.restorePlanningSave(ctx, actual, record)
		return reply, nil, err
	}
	if !validRecoveredPlanningApplication(actual, checkpoint, disposition, record) {
		return contracts.PlanningReply{}, nil, errors.New("planning owner application does not match the original effect")
	}
	if disposition == brokercontracts.PlanningStoreDispositionCommitted {
		gateway.finishPlanningDelivery(planningReplyKey{caller: caller, request: request.RequestId}, actual.OwnerApplication)
		return contracts.PlanningReply{Outcome: "refused", RequestId: request.RequestId}, nil, nil
	}
	return contracts.PlanningReply{}, actual, nil
}

func (gateway *OperationGateway) readOriginalPlanningEffect(ctx context.Context, original brokercontracts.PlanningSaveExchange) (*brokercontracts.ProjectRecordsResult, error) {
	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: rand.Text(), RequestId: "reconciliation"},
		Original: original,
	}
	result, open, err := gateway.readRecords(ctx, &brokercontracts.RecordSelection{Caller: original.Caller, PlanningSaveRead: &query})
	if err != nil {
		return nil, err
	}
	if !open || result == nil || result.Blocker != nil || result.PlanningSaveRead == nil {
		return nil, errors.New("planning save outcome remains unresolved")
	}
	actual := result.PlanningSaveRead
	if actual.Query.Exchange != query.Exchange || !brokercontracts.SamePlanningSaveExchange(actual.Query.Original, original) ||
		actual.CurrentCheckpoint == nil || !brokercontracts.SamePlanningSaveExchange(actual.CurrentCheckpoint.Original, original) {
		return nil, errors.New("planning store reconciliation does not match the original effect")
	}
	checkpoint, err := brokercontracts.PlanningCheckpointIdentity(*actual.CurrentCheckpoint)
	if err != nil || checkpoint != actual.CurrentCheckpoint.CheckpointIdentity {
		return nil, errors.New("planning checkpoint identity could not be verified")
	}
	return result, nil
}

func validRecoveredPlanningApplication(actual *brokercontracts.PlanningSaveReadReceipt, checkpoint string, disposition brokercontracts.PlanningStoreDisposition, record *brokercontracts.RequestEvidence) bool {
	application := *actual.OwnerApplication
	result := actual.OriginalReceipt.PlanningResult
	if !brokercontracts.SamePlanningSaveExchange(application.Original, result.Saved) ||
		application.StoreReceiptId != result.ReceiptId || application.CheckpointIdentity != checkpoint ||
		application.AcceptedStateIdentity == "" || record == nil || record.RequestId != result.Saved.PlanningRequestId ||
		record.CallerId != result.Saved.Caller.PrincipalId {
		return false
	}
	queue, err := brokercontracts.PlanningQueueDispositionIdentity(application)
	if err != nil || queue != application.QueueDispositionIdentity ||
		!brokercontracts.PlanningQueueMatchesApplication(*actual.CurrentCheckpoint, application, disposition) {
		return false
	}
	stored, err := brokercontracts.PlanningSavePayloadIdentity(result.Saved.Caller, result.Saved.PinnedRevisionKey, *record)
	if err != nil || stored != application.AcceptedStateIdentity {
		return false
	}
	if disposition == brokercontracts.PlanningStoreDispositionCommitted {
		return record.Closed && stored == result.Saved.PayloadId
	}
	return !record.Closed
}
