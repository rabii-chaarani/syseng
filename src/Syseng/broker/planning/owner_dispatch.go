package planning

import (
	"context"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func handleUnknownContinuation(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch) error {
	request, err := readUnknownContinuationRequest(dispatch)
	if err != nil {
		return err
	}
	lifecycle, err := newUnknownPlanningLifecycle()
	if err != nil {
		return fmt.Errorf("create UC02 request lifecycle: %w", err)
	}
	snapshot, err := runUnknownPlanningLifecycle(ctx, lifecycle, dispatch.Caller, request)
	if err != nil {
		return fmt.Errorf("evaluate UC02 continuation: %w", err)
	}
	reply, err := readUnknownPlanningReply(snapshot, dispatch.Caller, request)
	if err != nil {
		return err
	}
	return stagePlanningReply(ctx, port.Staged, reply)
}
