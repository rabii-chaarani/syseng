package gateway

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var planningInvocationSequence atomic.Uint64

func (gateway *OperationGateway) dispatchPlanningContinuation(ctx context.Context, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning) (contracts.PlanningReply, error) {
	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId: fmt.Sprintf("planning-%d", planningInvocationSequence.Add(1)),
		Caller:       caller,
		Request:      request,
	}
	if err := sendPlanningDispatch(ctx, gateway.Plans.Dispatch, dispatch); err != nil {
		return contracts.PlanningReply{}, err
	}
	gateway.planningPending = true
	return gateway.receivePlanningReply(ctx, request.RequestId)
}

func sendPlanningDispatch(ctx context.Context, port chan<- brokercontracts.WorkflowDispatch, dispatch brokercontracts.WorkflowDispatch) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = errors.New("planning workflow dispatch channel is closed")
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- dispatch:
		return nil
	}
}
