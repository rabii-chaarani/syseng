package gateway

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) ContinuePlanning(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning) (contracts.PlanningReply, error) {
	return gateway.continuePlanning(ctx, caller, request, nil)
}

// ContinuePlanningForDelivery binds the post-receipt callback to the actual
// staged effect. The broker invokes it only after unbuffered caller delivery.
func (gateway *OperationGateway) ContinuePlanningForDelivery(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning) (contracts.PlanningReply, func(context.Context, contracts.PlanningReply) error, error) {
	var staged *planningSaveOperation
	reply, err := gateway.continuePlanning(ctx, caller, request, &staged)
	return gateway.planningDelivery(reply, staged, err)
}

func (gateway *OperationGateway) planningDelivery(reply contracts.PlanningReply, staged *planningSaveOperation, err error) (contracts.PlanningReply, func(context.Context, contracts.PlanningReply) error, error) {
	if err != nil || staged == nil {
		return reply, nil, err
	}
	return reply, func(deliveryCtx context.Context, observed contracts.PlanningReply) error {
		if gateway.PlanningLifetime != nil {
			deliveryCtx = gateway.PlanningLifetime
		}
		return gateway.observePlanningDelivery(deliveryCtx, staged, observed)
	}, nil
}

func (gateway *OperationGateway) continuePlanning(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning, staged **planningSaveOperation) (contracts.PlanningReply, error) {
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
		return gateway.continueRetainedPlanning(ctx, caller, request, staged)
	}
	if err := gateway.requireUnknownPlanningRequest(ctx, caller, request.RequestId); err != nil {
		return contracts.PlanningReply{}, err
	}
	return gateway.dispatchPlanningContinuation(ctx, caller, request)
}
