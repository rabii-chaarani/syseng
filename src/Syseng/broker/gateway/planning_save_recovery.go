package gateway

import (
	"context"
	"crypto/rand"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) readFencedPlanningContinuation(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning, record *brokercontracts.RequestEvidence, discovered *brokercontracts.PlanningSaveCheckpoint) (contracts.PlanningReply, bool, error) {
	original := discovered.Original
	if original.Caller != caller || original.PlanningRequestId != request.RequestId || original.EffectId == "" {
		return contracts.PlanningReply{}, false, errors.New("planning save fence does not match the authenticated request")
	}
	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: rand.Text(), RequestId: "reconciliation"},
		Original: original,
	}
	result, open, err := gateway.readRecords(ctx, &brokercontracts.RecordSelection{Caller: caller, PlanningSaveRead: &query})
	if err != nil {
		return contracts.PlanningReply{}, false, err
	}
	if !open || result == nil || result.Blocker != nil || result.PlanningSaveRead == nil {
		return contracts.PlanningReply{}, false, errors.New("planning save outcome remains unresolved")
	}
	actual := result.PlanningSaveRead
	if actual.Query.Exchange != query.Exchange || !brokercontracts.SamePlanningSaveExchange(actual.Query.Original, original) ||
		actual.CurrentCheckpoint == nil || !brokercontracts.SamePlanningSaveExchange(actual.CurrentCheckpoint.Original, original) {
		return contracts.PlanningReply{}, false, errors.New("planning store reconciliation does not match the original effect")
	}
	checkpoint, err := brokercontracts.PlanningCheckpointIdentity(*actual.CurrentCheckpoint)
	if err != nil || checkpoint != actual.CurrentCheckpoint.CheckpointIdentity {
		return contracts.PlanningReply{}, false, errors.New("planning checkpoint identity could not be verified")
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(original, actual.OriginalReceipt)
	if err != nil {
		return contracts.PlanningReply{}, false, errors.New("planning save outcome remains unresolved")
	}
	if actual.OwnerApplication == nil {
		if disposition != brokercontracts.PlanningStoreDispositionNotCommitted {
			return contracts.PlanningReply{}, false, errors.New("the original planning save remains fenced pending independently observed publication")
		}
		reply, err := gateway.restoreFailedPlanningSave(ctx, actual, record)
		return reply, err == nil, err
	}
	if !validRecoveredPlanningApplication(actual, checkpoint, disposition, record) {
		return contracts.PlanningReply{}, false, errors.New("planning owner application does not match the original effect")
	}
	if disposition == brokercontracts.PlanningStoreDispositionCommitted {
		return contracts.PlanningReply{Outcome: "refused", RequestId: request.RequestId}, true, nil
	}
	if original.PinnedRevisionKey != nil {
		return contracts.PlanningReply{}, false, errors.New("the retained pin needs an independently attributed Planning read")
	}
	return contracts.PlanningReply{}, false, nil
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
