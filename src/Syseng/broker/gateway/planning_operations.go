package gateway

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) ContinuePlanning(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning) (contracts.PlanningReply, error) {
	if err := validatePlanningContinuation(ctx, gateway, caller, request); err != nil {
		return contracts.PlanningReply{}, err
	}
	if err := gateway.acquireAdmission(ctx); err != nil {
		return contracts.PlanningReply{}, err
	}
	if err := gateway.discardPendingPlanningReply(ctx); err != nil {
		gateway.releaseAdmission()
		return contracts.PlanningReply{}, err
	}
	enabled := brokercontracts.PlanningSaveReceiptsEnabled()
	if enabled {
		key := planningReplyKey{caller: caller, request: request.RequestId}
		operation := gateway.pendingPlanningDelivery[key]
		if operation != nil && !operation.deliveryObserved && operation.storeReceipt.PlanningResult.Disposition == brokercontracts.PlanningStoreDispositionCommitted {
			waiting, err := gateway.queuePlanningContinuation(ctx, operation, request)
			gateway.releaseAdmission()
			if err != nil {
				return contracts.PlanningReply{}, err
			}
			select {
			case reply := <-waiting:
				return reply, nil
			case <-ctx.Done():
				return contracts.PlanningReply{}, ctx.Err()
			}
		}
	}
	defer gateway.releaseAdmission()
	if enabled {
		return gateway.continueRetainedPlanning(ctx, caller, request)
	}
	if err := gateway.requireUnknownPlanningRequest(ctx, caller, request.RequestId); err != nil {
		return contracts.PlanningReply{}, err
	}
	return gateway.dispatchPlanningContinuation(ctx, caller, request)
}
