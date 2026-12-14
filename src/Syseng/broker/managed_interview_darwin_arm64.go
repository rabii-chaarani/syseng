package broker

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	design "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// Only trusted broker composition can supply the managed profile. An agent
// cannot enable it, choose an order, or supply a readback in a DesignCall.
func continueFirstNeeds(ctx context.Context, d bc.WorkflowDispatch, admitted *gateway.SourcePublication, managed *gateway.ManagedFirstUse, staged *bc.StagedWorkflowResult, trace design.OpeningDesignTrace) (*bc.StagedWorkflowResult, string, error) {
	if managed == nil || trace.OrderAction == "" {
		return staged, "ordinaryInterview", nil
	}
	state := "unavailable"
	ops, err := managed.OpenFirstNeeds(ctx, admitted, d, first.Completed(d.InvocationId))
	if err == nil {
		state, err = design.InitializeFirstNeeds(ctx, ops)
	}
	if err == nil && (state == "ordinaryInterview" || state == "firstNeedsAvailable") {
		return staged, state, nil
	}
	if ctx.Err() != nil {
		return nil, state, ctx.Err()
	}
	reply := api.DesignReply{Outcome: api.UC01OutcomeUnavailable, Reason: sourcepublication.FirstNeedsUnavailable}
	effect, _, err := sourcepublication.ForDesignReply(d.InvocationId, reply)
	if err != nil {
		return nil, state, err
	}
	return &bc.StagedWorkflowResult{Reply: reply, Effects: []bc.StagedEffect{effect}}, state, nil
}
