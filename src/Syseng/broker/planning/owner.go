package planning

import (
	"context"
	"errors"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func RunPlanningOperationOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	if ctx == nil {
		return errors.New("UC02 planning owner requires a context")
	}
	if port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC02 planning workflow port is incomplete")
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case dispatch, ok := <-port.Dispatch:
			if !ok {
				return nil
			}
			if err := handleUnknownContinuation(ctx, port, dispatch); err != nil {
				return fmt.Errorf("UC02 invocation %q: %w", dispatch.InvocationId, err)
			}
		}
	}
}
