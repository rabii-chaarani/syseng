package gateway

import (
	"context"
	"errors"
)

func (gateway *OperationGateway) discardPendingPlanningReply(ctx context.Context) error {
	if !gateway.planningPending {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case _, ok := <-gateway.Plans.Staged:
		gateway.planningPending = false
		if !ok {
			return errors.New("planning workflow reply channel is closed")
		}
		return nil
	}
}
