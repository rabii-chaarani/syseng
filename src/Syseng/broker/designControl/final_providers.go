package designcontrol

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// FinalProviders belong to the protected assembly, runner and engineer lanes.
// An agent cannot submit final checks, simulation results or confirmation.
type FinalProviders struct {
	Inspect func(context.Context, []bc.UC01WorkingDraftSource) (owner.UC01FinalValidationPlan, error)
	Run     func(context.Context, api.UC01RevisionBinding, string) (owner.UC01AgreedScenario, error)
	// Observe retrieves current evidence for an existing run without launching it.
	Observe func(context.Context, api.UC01RevisionBinding, string) (owner.UC01AgreedScenario, error)
}

// FinalStatus only projects a checkpoint already established on the
// protected review channel. An agent cannot initiate or settle review.
func (d GovernedDesign) FinalStatus(ctx context.Context, a api.AgentAttempt, check func() first.Check) (api.DesignReply, error) {
	if !d.Enabled || d.Records == nil || check == nil || a.Caller.Role != api.CallerRoleAgent || a.Operation != "syseng_design" {
		return api.DesignReply{}, errDesignUnavailable
	}
	outcome, err := d.Records.FinalStatus(ctx, a, check())
	if err != nil {
		return api.DesignReply{}, errDesignUnavailable
	}
	switch outcome {
	case api.UC01OutcomeComplete:
		return api.DesignReply{Outcome: outcome, Reason: "final review completed"}, nil
	case api.UC01OutcomeQuestion:
		return api.DesignReply{Outcome: outcome, Reason: "awaiting final engineer review"}, nil
	default:
		return api.DesignReply{}, errDesignUnavailable
	}
}
