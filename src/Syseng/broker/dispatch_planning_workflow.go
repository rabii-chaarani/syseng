package broker

import (
	"context"
	"fmt"

	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// DispatchContinuePlanning handles the modeled call on the existing authenticated engineer workflow port.
func DispatchContinuePlanning(
	ctx context.Context,
	port contracts.EngineerWorkflowPort,
	caller contracts.AuthenticatedCaller,
	gateway *operationgateway.OperationGateway,
) error {
	var dispatchErr error
	err := DispatchEngineerWorkflow(ctx, port, func(ctx context.Context, call contracts.EngineerCall) contracts.WorkflowReply {
		request, ok := call.(contracts.ContinuePlanning)
		if !ok {
			if pointer, pointerOK := call.(*contracts.ContinuePlanning); pointerOK && pointer != nil {
				request = *pointer
			} else {
				dispatchErr = fmt.Errorf("unsupported engineer workflow call %T", call)
				return nil
			}
		}
		reply, err := gateway.ContinuePlanning(ctx, caller, request)
		if err != nil {
			dispatchErr = err
			return nil
		}
		return reply
	})
	if dispatchErr != nil {
		return dispatchErr
	}
	return err
}
