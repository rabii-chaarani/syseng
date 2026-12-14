package modeladapter

import "errors"

var errScenarioFlowProjection = errors.New("OpenSysML scenario flow projection is incomplete")

func (m *scenarioAPIModel) hasStartBehavior(action apiElement) (bool, error) {
	// The pinned export resolves both authored and inherited usages for the selected action.
	actions := m.effectiveStartTargets(action.EffectiveUsage)
	for _, reference := range action.EffectiveUsage {
		connection, isStart, err := m.startConnection(reference)
		if err != nil {
			return false, err
		}
		if !isStart {
			continue
		}
		if runnable, err := m.runnableStartTarget(connection, actions); runnable || err != nil {
			return runnable, err
		}
	}
	return false, nil
}

func (m *scenarioAPIModel) startConnection(reference apiReference) (apiElement, bool, error) {
	connection, exists := m.byID[reference.ID]
	if !exists {
		return apiElement{}, false, errScenarioFlowProjection
	}
	if connection.Type != "SuccessionAsUsage" {
		return connection, false, nil
	}
	source := connection.SourceFeature.ID
	if _, exists := m.byID[source]; !exists {
		return apiElement{}, false, errScenarioFlowProjection
	}
	return connection, m.typeNames[source] == "Actions::Action::start", nil
}
