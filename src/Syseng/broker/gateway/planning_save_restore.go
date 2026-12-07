package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) restorePlanningSave(ctx context.Context, store *brokercontracts.PlanningSaveReadReceipt, record *brokercontracts.RequestEvidence) (contracts.PlanningReply, error) {
	checkpoint := store.CurrentCheckpoint
	original := checkpoint.Original
	receipt := store.OriginalReceipt
	committed := receipt.Committed
	if !gateway.SolePlanningOwner || record == nil || record.Closed != committed || record.RequestId != original.PlanningRequestId ||
		record.CallerId != original.Caller.PrincipalId {
		return contracts.PlanningReply{}, errors.New("the original Planning owner cannot be independently restored")
	}
	activeID, err := brokercontracts.PlanningSavePayloadIdentity(original.Caller, original.PinnedRevisionKey, *record)
	if err != nil {
		return contracts.PlanningReply{}, err
	}
	completed := *record
	completed.Closed = true
	payload, err := brokercontracts.PlanningSavePayloadIdentity(original.Caller, original.PinnedRevisionKey, completed)
	if err != nil || payload != original.PayloadId {
		return contracts.PlanningReply{}, errors.New("recovered Planning candidate does not match the saved effect")
	}
	observation := &brokercontracts.PlanningSaveCheckpointObservation{
		Checkpoint: *checkpoint, VerifiedContextIdentity: checkpoint.CheckpointIdentity,
		VerifiedPayloadIdentity: payload, SoleOwnerVerified: true,
	}
	if err := sendPlanningValue(ctx, gateway.Plans.PlanningRestore, observation); err != nil {
		return contracts.PlanningReply{}, err
	}
	gateway.planningPending = true
	gateway.planningReceiptFlow = true
	if err := gateway.awaitPlanningRestore(ctx, original); err != nil {
		return contracts.PlanningReply{}, err
	}
	proof := &brokercontracts.PlanningSettlementProof{Saved: original, Publication: store.RetainedPublication}
	reply := contracts.PlanningReply{RequestId: original.PlanningRequestId, Outcome: "refused"}
	if !committed {
		detail := *receipt.Blocker
		proof.Diagnostic = &brokercontracts.PlanningDiagnosticVerification{
			ReceiptId: receipt.PlanningResult.ReceiptId, OriginalDetail: detail,
			OriginalBytesBase64: *receipt.PlanningResult.DiagnosticBytesBase64, ValidOriginalUTF8: true, HasReportableContent: true,
		}
		reply.Outcome = "saveBlocker"
		reply.Details = []string{detail}
	}
	operation := &planningSaveOperation{
		expected: original, activeID: activeID, completed: completed, storeReceipt: receipt,
		checkpoint: checkpoint,
	}
	if err := sendPlanningValue(ctx, gateway.Plans.PlanningOutcome, proof); err != nil {
		return contracts.PlanningReply{}, err
	}
	if err := gateway.awaitPlanningApplication(ctx, operation, proof); err != nil {
		return contracts.PlanningReply{}, err
	}
	gateway.finishPlanningDelivery(planningReplyKey{caller: original.Caller, request: original.PlanningRequestId}, operation.application)
	return reply, nil
}

func (gateway *OperationGateway) awaitPlanningRestore(ctx context.Context, original brokercontracts.PlanningSaveExchange) error {
	var receiptRead bool
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case selectRead, ok := <-gateway.Plans.RecordSelection:
			if !ok {
				return errors.New("planning restore record port is closed")
			}
			gateway.planningOwnerResponse = planningOwnerNeedsRecords
			var result *brokercontracts.ProjectRecordsResult
			if selectRead != nil && selectRead.Caller == original.Caller && selectRead.PlanningSaveRead != nil &&
				selectRead.PlanningSaveRead.Exchange.InvocationId != "" &&
				selectRead.PlanningSaveRead.Exchange != original.Exchange &&
				brokercontracts.SamePlanningSaveExchange(selectRead.PlanningSaveRead.Original, original) {
				actual, found, err := gateway.readRecords(ctx, &brokercontracts.RecordSelection{
					Caller: original.Caller, PlanningSaveRead: selectRead.PlanningSaveRead,
				})
				if err != nil {
					return err
				}
				if found && actual != nil && actual.Blocker == nil && actual.PlanningSaveRead != nil &&
					actual.PlanningSaveRead.Query.Exchange == selectRead.PlanningSaveRead.Exchange &&
					brokercontracts.SamePlanningSaveExchange(actual.PlanningSaveRead.Query.Original, original) {
					result = actual
					receiptRead = true
				}
			}
			if err := gateway.sendPlanningRecordsResponse(ctx, result); err != nil {
				return err
			}
		case staged, ok := <-gateway.Plans.Staged:
			if !ok || staged == nil || staged.Reply != nil || len(staged.Effects) != 0 || !receiptRead {
				gateway.planningPending = false
				gateway.planningReceiptFlow = false
				return errors.New("planning owner did not acknowledge restoring the original effect")
			}
			return nil
		}
	}
}
