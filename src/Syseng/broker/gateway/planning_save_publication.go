package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type planningReplyKey struct {
	caller  contracts.AuthenticatedCaller
	request string
}

func (gateway *OperationGateway) observePlanningDelivery(ctx context.Context, original *planningSaveOperation, reply contracts.PlanningReply) error {
	if ctx == nil || gateway == nil {
		return errors.New("planning delivery requires a gateway and context")
	}
	if err := gateway.acquireAdmission(ctx); err != nil {
		return err
	}
	defer gateway.releaseAdmission()
	if err := gateway.discardPendingPlanningReply(ctx); err != nil {
		return err
	}
	key := planningReplyKey{caller: original.expected.Caller, request: original.expected.PlanningRequestId}
	operation := gateway.pendingPlanningDelivery[key]
	if operation == nil {
		return nil
	}
	if operation != original {
		return errors.New("planning delivery does not match the active original effect")
	}
	if _, err := operation.verifyReply(reply); err != nil {
		return err
	}

	operation.deliveryObserved = true
	outcome := &brokercontracts.PlanningSettlementProof{Saved: operation.expected}
	receipt := operation.storeReceipt.PlanningResult
	if receipt.Disposition == brokercontracts.PlanningStoreDispositionCommitted {
		outcome.Publication = operation.observedPlan(reply)
		identity, err := gateway.retainPlanningPublication(ctx, operation, outcome.Publication)
		if err != nil {
			return err
		}
		recovered, err := gateway.reconcileObservedPlanningPublication(ctx, key, operation, identity)
		if err != nil || recovered {
			return err
		}
	} else {
		outcome.Diagnostic = &brokercontracts.PlanningDiagnosticVerification{
			ReceiptId: receipt.ReceiptId, OriginalDetail: *operation.storeReceipt.Blocker,
			OriginalBytesBase64: *receipt.DiagnosticBytesBase64, ValidOriginalUTF8: true, HasReportableContent: true,
		}
	}
	if err := sendPlanningValue(ctx, gateway.Plans.PlanningOutcome, outcome); err != nil {
		return err
	}
	gateway.planningPending = true
	gateway.planningReceiptFlow = true
	if err := gateway.awaitPlanningApplication(ctx, operation, outcome); err != nil {
		return err
	}
	gateway.finishPlanningDelivery(key, operation.application)
	return nil
}

func (gateway *OperationGateway) retainPlanningPublication(ctx context.Context, operation *planningSaveOperation, publication *brokercontracts.PlanningReplyPublicationEvidence) (string, error) {
	identity, err := brokercontracts.VerifiedPlanningPublication(operation.expected, operation.storeReceipt, &operation.completed, publication)
	if err != nil {
		return "", err
	}
	ack, err := gateway.writePlanningRecords(ctx, &brokercontracts.ProjectRecordUpdate{
		Caller: operation.expected.Caller, PlanningPublication: publication,
	})
	if err != nil {
		return "", err
	}
	if ack == nil || !ack.Committed || ack.Blocker != nil || ack.PlanningPublicationIdentity == nil ||
		*ack.PlanningPublicationIdentity != identity {
		return "", errors.New("independently observed Planning publication was not durably acknowledged")
	}
	return identity, nil
}

// A lost append or application acknowledgement can leave live owner state
// behind SQLite. Compare the current fence before applying observed delivery.
func (gateway *OperationGateway) reconcileObservedPlanningPublication(ctx context.Context, key planningReplyKey, operation *planningSaveOperation, observedIdentity string) (bool, error) {
	current, err := gateway.readOriginalPlanningEffect(ctx, operation.expected)
	if err != nil {
		return false, err
	}
	actual := current.PlanningSaveRead
	retainedIdentity, err := brokercontracts.VerifiedPlanningPublication(operation.expected, actual.OriginalReceipt, current.Planning, actual.RetainedPublication)
	if err != nil || retainedIdentity != observedIdentity {
		return false, errors.New("the retained Planning publication differs from the observed delivery")
	}
	checkpoint := actual.CurrentCheckpoint.CheckpointIdentity
	if actual.OwnerApplication != nil {
		if !validRecoveredPlanningApplication(actual, checkpoint, brokercontracts.PlanningStoreDispositionCommitted, current.Planning) {
			return false, errors.New("planning owner application does not match the original effect")
		}
		gateway.finishPlanningDelivery(key, actual.OwnerApplication)
		return true, nil
	}
	if operation.checkpoint.CheckpointIdentity == checkpoint {
		return false, nil
	}
	_, err = gateway.restorePlanningSave(ctx, actual, current.Planning)
	return err == nil, err
}

func (gateway *OperationGateway) finishPlanningDelivery(key planningReplyKey, application *brokercontracts.PlanningSaveApplicationReceipt) {
	operation := gateway.pendingPlanningDelivery[key]
	if operation == nil || application == nil || !brokercontracts.SamePlanningSaveExchange(operation.expected, application.Original) {
		return
	}
	delete(gateway.pendingPlanningDelivery, key)
	delete(gateway.planningInputs, key)
	for _, refusal := range application.RefusedRetries {
		if waiter := operation.waiting[refusal.InvocationId]; waiter != nil {
			waiter <- contracts.PlanningReply{RequestId: refusal.RequestIdentity, Outcome: "refused"}
		}
	}
}

func (gateway *OperationGateway) awaitPlanningApplication(ctx context.Context, operation *planningSaveOperation, proof *brokercontracts.PlanningSettlementProof) error {
	var persisted bool
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case update, ok := <-gateway.Plans.RecordUpdate:
			if !ok {
				return errors.New("planning owner application port is closed")
			}
			gateway.planningOwnerResponse = planningOwnerNeedsReceipt
			var receipt *brokercontracts.StoreReceipt
			if !persisted && operation.matchesOwnerApplication(update, proof) {
				var err error
				receipt, err = gateway.writePlanningRecords(ctx, update)
				if err != nil {
					return err
				}
				persisted = receipt != nil && receipt.Committed && receipt.Blocker == nil &&
					receipt.PlanningCheckpointIdentity != nil && *receipt.PlanningCheckpointIdentity == operation.checkpoint.CheckpointIdentity
				if persisted {
					operation.application = update.PlanningApplication
				}
			}
			if err := gateway.sendPlanningCommitResponse(ctx, receipt); err != nil {
				return err
			}
		case staged, ok := <-gateway.Plans.Staged:
			gateway.planningPending = false
			gateway.planningReceiptFlow = false
			if !ok || staged == nil || staged.Reply != nil || len(staged.Effects) != 0 || !persisted {
				return errors.New("planning owner application was not durably established")
			}
			return nil
		}
	}
}

func (operation *planningSaveOperation) matchesOwnerApplication(update *brokercontracts.ProjectRecordUpdate, proof *brokercontracts.PlanningSettlementProof) bool {
	if update == nil || update.Caller != operation.expected.Caller || update.PlanningApplication == nil ||
		update.Design != nil || update.Examination != nil || update.PlanningRules != nil ||
		update.Planning != nil || update.PlanningSave != nil || update.PlanningCheckpoint != nil || update.PlanningPublication != nil {
		return false
	}
	application := *update.PlanningApplication
	if !brokercontracts.SamePlanningSaveExchange(proof.Saved, application.Original) ||
		application.StoreReceiptId != operation.storeReceipt.PlanningResult.ReceiptId ||
		operation.checkpoint == nil || application.CheckpointIdentity != operation.checkpoint.CheckpointIdentity ||
		application.AcceptedStateIdentity == "" ||
		!brokercontracts.PlanningQueueMatchesApplication(*operation.checkpoint, application, operation.storeReceipt.PlanningResult.Disposition) {
		return false
	}
	accepted := operation.activeID
	if proof.Publication != nil {
		accepted = proof.Publication.AcceptedStateIdentity
	}
	if application.AcceptedStateIdentity != accepted {
		return false
	}
	queue, err := brokercontracts.PlanningQueueDispositionIdentity(application)
	return err == nil && queue == application.QueueDispositionIdentity
}

func (operation *planningSaveOperation) observedPlan(reply contracts.PlanningReply) *brokercontracts.PlanningReplyPublicationEvidence {
	return &brokercontracts.PlanningReplyPublicationEvidence{
		Saved: operation.expected, StoreReceiptId: operation.storeReceipt.PlanningResult.ReceiptId,
		AcceptedStateIdentity: operation.expected.PayloadId, DeliveredToAdmittedCaller: true,
		DeliveredRequestId: reply.RequestId, DeliveredPlan: reply.ReturnedPlan,
	}
}
