package designcontrol

import (
	"context"
	"errors"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// CompleteDesign evaluates the protected assembly and its observed checks.
// The owner obtains new simulation and engineer evidence only after the
// generated action reaches the corresponding gate. No checkpoint is written.
func CompleteDesign(ctx context.Context, order []string, ledger bc.UC01ReviewLedger, plan owner.UC01FinalValidationPlan,
	run func(context.Context, api.UC01RevisionBinding, string) (owner.UC01AgreedScenario, error),
	confirm func(context.Context, owner.UC01FinalOffer) (owner.UC01FinalReply, error)) (owner.UC01FinalResult, error) {
	schedule, err := projectSchedule(order, ledger)
	if err != nil || len(schedule.PendingStages) > 0 || plan.Assembled.Revision.StageName != schedule.FinalStage {
		return owner.UC01FinalResult{Outcome: api.UC01OutcomeBlocked, Reason: "the selected stages need current approvals before final validation"}, nil
	}
	if !currentAssembly(ledger) {
		return owner.UC01FinalResult{Outcome: api.UC01OutcomeBlocked, Reason: "working drafts differ from the approved checkpoint"}, nil
	}
	plan.Confirmation = nil
	plan.Observations = nil
	evaluate := func() (owner.UC01FinalResult, error) {
		slots, err := runReviewAction(ctx, "SysengUC01Final::EvaluateFinalValidation", map[string]any{"finalPlan": plan, "approvedWork": ledger, "stages": order[:len(order)-1]})
		if err != nil {
			return owner.UC01FinalResult{}, err
		}
		return modelvalue.ToGo[owner.UC01FinalResult](slots["finalResult"], nil)
	}
	result, err := evaluate()
	if err != nil || result.SimulationEvidence == nil || len(plan.AgreedIds) == 0 || run == nil {
		return result, err
	}
	for i, id := range plan.AgreedIds {
		if !identified(id) || slices.Contains(plan.AgreedIds[:i], id) {
			return result, nil
		}
	}
	for _, id := range plan.AgreedIds {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		observation, err := run(ctx, plan.Assembled.Revision, id)
		if err != nil {
			return result, err
		}
		if observation.ScenarioId != id {
			return result, errors.New("scenario identity changed during final validation")
		}
		plan.Observations = append(plan.Observations, observation)
	}
	result, err = evaluate()
	if err != nil || result.Offered == nil || confirm == nil {
		return result, err
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	reply, err := confirm(ctx, *result.Offered)
	if err != nil {
		return result, err
	}
	plan.Confirmation = &reply
	return evaluate()
}

func currentAssembly(ledger bc.UC01ReviewLedger) bool {
	if len(ledger.Working) != len(ledger.Approved) {
		return false
	}
	for _, approval := range ledger.Approved {
		draft := approval.ReviewedOffer.Draft
		if !slices.ContainsFunc(ledger.Working, func(current api.UC01Draft) bool { return reflect.DeepEqual(draft, current) }) {
			return false
		}
	}
	return true
}
