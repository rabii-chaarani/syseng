package gateway

import (
	"context"
	"crypto/rand"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ReconcilePlanningReceipt is for trusted transport recovery after a restart.
// observed must be the value independently received by the authenticated
// caller, never a copy of the broker's transmission or the stored record.
func (g *OperationGateway) ReconcilePlanningReceipt(ctx context.Context, caller api.AuthenticatedCaller, observed api.PlanningReply) error {
	request := api.ContinuePlanning{RequestId: observed.RequestId}
	if err := validatePlanningContinuation(ctx, g, caller, request); err != nil {
		return err
	}
	if !bc.PlanningAdmissionEnabled() || !g.SolePlanningOwner || observed.ReturnedPlan == nil || observed.Outcome != "plan" {
		return errors.New("original planning receipt required")
	}
	if err := g.acquireAdmission(ctx); err != nil {
		return err
	}
	defer g.releaseAdmission()
	if err := g.discardPendingPlanningReply(ctx); err != nil {
		return err
	}
	if g.pendingPlanningDelivery[planningReplyKey{caller: caller, request: request.RequestId}] != nil {
		return errors.New("live delivery requires its original observer")
	}
	current, err := g.readPlanningRequest(ctx, caller, request.RequestId, rand.Text(), "receipt")
	if err != nil {
		return err
	}
	if current.PlanningSaveRead == nil || current.PlanningSaveRead.CurrentCheckpoint == nil {
		return errors.New("no original planning checkpoint")
	}
	checkpoint := current.PlanningSaveRead.CurrentCheckpoint
	original := checkpoint.Original
	if original.Caller != caller || original.PlanningRequestId != request.RequestId {
		return errors.New("receipt belongs to a different owner")
	}
	snapshot, err := g.readOriginalPlanningEffect(ctx, original)
	if err != nil {
		return err
	}
	if snapshot.Planning == nil || !snapshot.Planning.Closed {
		return errors.New("completed record unavailable")
	}
	operation := planningSaveOperation{expected: original, completed: *snapshot.Planning, storeReceipt: snapshot.PlanningSaveRead.OriginalReceipt}
	if _, err := operation.verifyReply(observed); err != nil {
		return err
	}
	if _, err := g.retainPlanningPublication(ctx, &operation, operation.observedPlan(observed)); err != nil {
		return err
	}
	_, _, err = g.readFencedPlanningContinuation(ctx, caller, request, checkpoint)
	return err
}
