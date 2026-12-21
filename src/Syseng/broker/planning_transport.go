package broker

import (
	"context"
	"errors"
	"fmt"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type planningDelivery struct {
	reply   api.WorkflowReply
	observe func(context.Context, api.PlanningReply) error
}

func (d *planningDelivery) run(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller, request any) error {
	var err error
	switch r := contractValue(request).(type) {
	case api.StartPlanning:
		d.reply, d.observe, err = g.StartPlanningForDelivery(ctx, c, r)
	case api.ContinuePlanning:
		d.reply, d.observe, err = g.ContinuePlanningForDelivery(ctx, c, r)
	case bc.ConfigurePlanningRules:
		d.reply, err = g.ConfigurePlanningRules(ctx, c, r)
	default:
		return fmt.Errorf("unsupported planning call %T", request)
	}
	return err
}

// Receipt channels belong to one protected caller invocation. A socket
// write or enqueue to the adapter does not constitute a delivery receipt.
func (d planningDelivery) settle(ctx context.Context, received <-chan api.PlanningReply) error {
	if d.observe == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case observed, open := <-received:
		if !open {
			return errors.New("planning receipt unavailable")
		}
		return d.observe(ctx, observed)
	}
}

func DispatchEngineerPlanning(ctx context.Context, port api.EngineerWorkflowPort, caller api.AuthenticatedCaller, g *gateway.OperationGateway, received <-chan api.PlanningReply) error {
	if !bc.PlanningAdmissionEnabled() || caller.Role != api.CallerRoleEngineer || received == nil {
		return errors.New("authenticated planning engineer and receipt lane required")
	}
	var delivery planningDelivery
	var operationErr error
	err := DispatchEngineerWorkflow(ctx, port, func(ctx context.Context, request api.EngineerCall) api.WorkflowReply {
		operationErr = delivery.run(ctx, g, caller, request)
		if operationErr != nil {
			return nil
		}
		return delivery.reply
	})
	if operationErr != nil {
		return operationErr
	}
	if err != nil {
		return err
	}
	return delivery.settle(ctx, received)
}

// DispatchPlanning uses the catalog's protected policy lane for the operation
// and for publication, with independent receipt after both fences complete.
func (e CatalogEndpoint) DispatchPlanning(ctx context.Context, host api.HostObservationPort, call api.AgentDispatch, g *gateway.OperationGateway, publish func(context.Context, api.WorkflowReply) error, received <-chan api.PlanningReply) error {
	if !bc.PlanningAdmissionEnabled() || call.Attempt.Caller.Role != api.CallerRoleAgent || received == nil || isNilContractValue(call.Request) {
		return errors.New("authenticated planning agent and receipt lane required")
	}
	var delivery planningDelivery
	e.Plan = func(d api.AgentDispatch) ([]gateway.ProtectedEffect, func() api.WorkflowReply) {
		effect := gateway.PlanningEffect(d.Attempt, func(fence context.Context) error {
			return delivery.run(fence, g, d.Attempt.Caller, d.Request)
		})
		return []gateway.ProtectedEffect{effect}, func() api.WorkflowReply { return delivery.reply }
	}
	// Reuse the admission lock when both paths share the same Records lane.
	var owner *gateway.OperationGateway
	if g != nil && g.Records == e.Records && g.BindAgentCall != nil && g.ToolAvailable != nil {
		owner = g
	}
	dispatch, err := e.dispatcher(owner)
	if err != nil {
		return err
	}
	if err := dispatch(ctx, host, call, publish); err != nil {
		return err
	}
	if delivery.reply == nil {
		return errors.New("planning invocation denied")
	}
	return delivery.settle(ctx, received)
}
