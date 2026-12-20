package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func (m *scenarioAPIModel) preflight(request contracts.ScenarioRequest) (contracts.ScenarioPreparation, resolvedScenario, []preparedScenarioInput, error) {
	if err := m.scenarioProjectionError(request.ScenarioKey); err != nil {
		return contracts.ScenarioPreparation{}, resolvedScenario{}, nil, err
	}
	scenario, found, ambiguous := m.resolveScenario(request.ScenarioKey)
	if !found {
		return unresolvedScenarioRefusal(request.ScenarioKey, ambiguous), resolvedScenario{}, nil, nil
	}
	inputs, missingInput, err := m.prepareInputs(scenario.action, request.SuppliedInputs)
	if err != nil {
		return contracts.ScenarioPreparation{}, resolvedScenario{}, nil, err
	}
	if missingInput != "" {
		return scenarioRefusal(contracts.ScenarioPreparationOutcomeMissingInput, "missing input "+missingInput, scenario.identity), resolvedScenario{}, nil, nil
	}
	starts, err := m.hasStartBehavior(scenario.action)
	if err != nil {
		return contracts.ScenarioPreparation{}, resolvedScenario{}, nil, err
	}
	if !starts {
		return scenarioRefusal(contracts.ScenarioPreparationOutcomeMissingStartBehaviour, "missing start action", scenario.identity), resolvedScenario{}, nil, nil
	}
	return contracts.ScenarioPreparation{}, scenario, inputs, nil
}
