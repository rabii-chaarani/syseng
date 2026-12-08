package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func (a *Adapter) storePreparedScenario(call contracts.ModelEvidenceCall, selection resolvedScenarioModel, scenario string, inputs []preparedScenarioInput, sources []byte) contracts.ModelEvidenceResult {
	binding := preparedScenario{
		exchange:   *call.Exchange,
		caller:     selection.caller,
		scope:      selection.scope,
		modelKey:   selection.modelKey,
		modelEntry: selection.modelEntry,
		scenario:   scenario,
		inputs:     inputs,
		sources:    sources,
	}
	preparation, err := a.scenarioState().prepareBinding(call.Exchange.InvocationId, scenarioPreparationRequestFor(call), binding)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	return contracts.ModelEvidenceResult{Scope: call.Scope, ScenarioPreparation: &preparation}
}

func (a *Adapter) storeScenarioRefusal(call contracts.ModelEvidenceCall, preparation contracts.ScenarioPreparation) contracts.ModelEvidenceResult {
	preparation, err := a.scenarioState().recordPreparation(call.Exchange.InvocationId, scenarioPreparationRequestFor(call), preparation, nil)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	return contracts.ModelEvidenceResult{Scope: call.Scope, ScenarioPreparation: &preparation}
}
