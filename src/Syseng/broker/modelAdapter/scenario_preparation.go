package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) prepareExercise(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	if err := ctx.Err(); err != nil {
		return blocked(call.Scope, err.Error())
	}
	selection, err := a.preparationSelection(call)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	request := scenarioPreparationRequestFor(call)
	previous, exists, err := a.scenarioState().existingPreparation(call.Exchange.InvocationId, request)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if exists {
		return contracts.ModelEvidenceResult{Scope: call.Scope, ScenarioPreparation: &previous}
	}
	return a.prepareBoundScenario(ctx, call, selection)
}

func (a *Adapter) applyScenarioPreflight(model *scenarioAPIModel, call contracts.ModelEvidenceCall, selection resolvedScenarioModel) contracts.ModelEvidenceResult {
	preparation, scenario, inputs, err := model.preflight(*call.Scenario)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if preparation.Outcome != "" {
		return a.storeScenarioRefusal(call, preparation)
	}
	return a.storePreparedScenario(call, selection, scenario.identity, inputs, model.sourceJSON)
}
