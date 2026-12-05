package planning

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func stagePlanningReply(ctx context.Context, port chan<- *brokercontracts.StagedWorkflowResult, reply contracts.PlanningReply) error {
	return sendPlanningResult(ctx, port, &brokercontracts.StagedWorkflowResult{
		Reply:   reply,
		Effects: []brokercontracts.StagedEffect{},
	})
}

func sendPlanningResult(ctx context.Context, port chan<- *brokercontracts.StagedWorkflowResult, result *brokercontracts.StagedWorkflowResult) (err error) {
	if port == nil {
		return errors.New("planning workflow reply channel is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = errors.New("planning workflow reply channel is closed")
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- result:
		return nil
	}
}
