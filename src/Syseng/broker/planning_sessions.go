package broker

import (
	"context"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (h *PlanningHost) Engineer(ctx context.Context, port api.EngineerWorkflowPort, caller api.AuthenticatedCaller, received <-chan api.PlanningReply) error {
	return DispatchEngineerPlanning(ctx, port, caller, h.owner, received)
}

func (h *PlanningHost) Agent(ctx context.Context, host api.HostObservationPort, call api.AgentDispatch, publish func(context.Context, api.WorkflowReply) error, received <-chan api.PlanningReply) error {
	return h.endpoint.DispatchPlanning(ctx, host, call, h.owner, publish, received)
}

// Receipt handles independently retained caller observations after restart.
func (h *PlanningHost) Receipt(ctx context.Context, caller api.AuthenticatedCaller, observed api.PlanningReply) error {
	return h.owner.ReconcilePlanningReceipt(ctx, caller, observed)
}
