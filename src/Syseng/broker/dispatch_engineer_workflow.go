package broker

import (
	"context"
	"errors"
	"reflect"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func DispatchEngineerWorkflow(
	ctx context.Context,
	port contracts.EngineerWorkflowPort,
	handler func(context.Context, contracts.EngineerCall) contracts.WorkflowReply,
) error {
	if ctx == nil {
		return errors.New("context is nil")
	}
	if port.Request == nil || port.Reply == nil {
		return errors.New("engineer workflow port is incomplete")
	}
	if handler == nil {
		return errors.New("engineer workflow handler is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	var call contracts.EngineerCall
	select {
	case <-ctx.Done():
		return ctx.Err()
	case request, ok := <-port.Request:
		if !ok {
			return errors.New("engineer workflow request channel is closed")
		}
		if isNilContractValue(request) {
			return errors.New("engineer workflow request is nil")
		}
		call = request
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	request := contractValue(call)
	reply := handler(ctx, call)
	if err := ctx.Err(); err != nil {
		return err
	}
	if isNilContractValue(reply) {
		return errors.New("engineer workflow handler returned a nil reply")
	}
	if !matchesEngineerReply(request, reply) {
		return errors.New("engineer workflow reply does not match the request")
	}
	return sendEngineerWorkflowReply(ctx, port.Reply, reply)
}

func isNilContractValue(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice, reflect.UnsafePointer:
		return v.IsNil()
	default:
		return false
	}
}

func sendEngineerWorkflowReply(ctx context.Context, port chan<- contracts.WorkflowReply, reply contracts.WorkflowReply) (err error) {
	// Sending to a closed Go channel panics, and the port has no close status to inspect.
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = errors.New("engineer workflow reply channel is closed")
			}
		}
	}()
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- reply:
		return nil
	}
}
