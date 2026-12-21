package designcontrol

import (
	"context"
	"reflect"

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
	Confirm func(context.Context, owner.UC01FinalOffer) (owner.UC01FinalReply, error)
}

func (d GovernedDesign) Finish(ctx context.Context, a api.AgentAttempt, check func() first.Check, p FinalProviders) (owner.UC01FinalResult, error) {
	var empty owner.UC01FinalResult
	if !d.Enabled || d.Records == nil || check == nil || p.Inspect == nil || p.Run == nil || p.Confirm == nil {
		return empty, errDesignUnavailable
	}
	head, err := d.Records.Assembly(ctx, a, check())
	if err != nil {
		return empty, err
	}
	current := func() bool {
		now, err := d.Records.Assembly(ctx, a, check())
		return err == nil && reflect.DeepEqual(head, now)
	}
	plan, err := p.Inspect(ctx, head.Sources)
	if err != nil {
		return empty, err
	}
	run := func(ctx context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
		if !current() {
			return owner.UC01AgreedScenario{}, errDesignUnavailable
		}
		return p.Run(ctx, r, id)
	}
	confirm := func(ctx context.Context, o owner.UC01FinalOffer) (owner.UC01FinalReply, error) {
		if !current() {
			return owner.UC01FinalReply{}, errDesignUnavailable
		}
		return p.Confirm(ctx, o)
	}
	result, err := CompleteDesign(ctx, head.Read.Schedule.EffectiveOrder, head.Ledger, plan, run, confirm)
	if err != nil {
		return empty, err
	}
	if !current() {
		return empty, errDesignUnavailable
	}
	return result, nil
}
