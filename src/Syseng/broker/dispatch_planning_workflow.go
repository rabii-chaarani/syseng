package broker

import (
	"context"
	"encoding/json"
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
	var observed contracts.PlanningReply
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
		if cap(port.Reply) == 0 && (reply.Outcome == "plan" || reply.Outcome == "saveBlocker") {
			// Keep independent evidence when the receiver owns the sent value.
			raw, err := json.Marshal(reply)
			if err == nil {
				err = json.Unmarshal(raw, &observed)
			}
			if err != nil {
				dispatchErr = fmt.Errorf("capture the exact planning reply: %w", err)
				return nil
			}
		}
		return reply
	})
	if dispatchErr != nil {
		return dispatchErr
	}
	if err != nil {
		return err
	}
	// A rendezvous confirms that the protected caller received the typed value.
	// A buffered send or native socket write requires its own delivery evidence.
	if cap(port.Reply) == 0 && (observed.Outcome == "plan" || observed.Outcome == "saveBlocker") {
		return gateway.ObservePlanningDelivery(ctx, caller, observed)
	}
	return nil
}
