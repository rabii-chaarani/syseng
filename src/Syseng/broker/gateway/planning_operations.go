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
	defer gateway.releaseAdmission()
	if err := gateway.discardPendingPlanningReply(ctx); err != nil {
		return contracts.PlanningReply{}, err
	}
	if brokercontracts.PlanningSaveReceiptsEnabled() {
		return gateway.continueRetainedPlanning(ctx, caller, request)
	}
	if err := gateway.requireUnknownPlanningRequest(ctx, caller, request.RequestId); err != nil {
		return contracts.PlanningReply{}, err
	}
	return gateway.dispatchPlanningContinuation(ctx, caller, request)
}
