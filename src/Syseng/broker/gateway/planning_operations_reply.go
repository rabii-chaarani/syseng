package gateway

import (
	"context"
	"errors"
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) receivePlanningReply(ctx context.Context, requestID string) (contracts.PlanningReply, error) {
	select {
	case <-ctx.Done():
		return contracts.PlanningReply{}, ctx.Err()
	case staged, ok := <-gateway.Plans.Staged:
		gateway.planningPending = false
		gateway.planningReceiptFlow = false
		if !ok {
			return contracts.PlanningReply{}, errors.New("planning workflow reply channel is closed")
		}
		if err := ctx.Err(); err != nil {
			return contracts.PlanningReply{}, err
		}
		if staged == nil || len(staged.Effects) != 0 {
			return contracts.PlanningReply{}, errors.New("planning workflow did not stage a receipt-free reply")
		}
		reply, ok := staged.Reply.(contracts.PlanningReply)
		if !ok {
			return contracts.PlanningReply{}, fmt.Errorf("planning workflow staged %T, want PlanningReply", staged.Reply)
		}
		if reply.RequestId != requestID {
			return contracts.PlanningReply{}, errors.New("planning workflow reply does not match the request")
		}
		return reply, nil
	}
}
