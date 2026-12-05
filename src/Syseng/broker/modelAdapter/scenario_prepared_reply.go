package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func scenarioPreparationRequestFor(call contracts.ModelEvidenceCall) scenarioPreparationRequest {
	scenario := *call.Scenario
	inputs := scenario.SuppliedInputs
	scenario.SuppliedInputs = nil
	scenario.SuppliedInputs = append(scenario.SuppliedInputs, inputs...)
	return scenarioPreparationRequest{exchange: *call.Exchange, scope: call.Scope, modelEntry: call.ModelEntry, scenario: scenario}
}

func cloneScenarioPreparation(preparation contracts.ScenarioPreparation) contracts.ScenarioPreparation {
	return contracts.ScenarioPreparation{
		Outcome:           preparation.Outcome,
		Reason:            cloneStringPointer(preparation.Reason),
		ResolvedScenario:  cloneStringPointer(preparation.ResolvedScenario),
		PreparedBindingId: cloneStringPointer(preparation.PreparedBindingId),
	}
}

func cloneStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}
