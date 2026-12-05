package modeladapter

func (m *scenarioAPIModel) runnableStartTarget(connection apiElement, actions map[string]struct{}) (bool, error) {
	targets, err := apiReferences(connection.TargetFeature)
	if err != nil || len(targets) == 0 {
		return false, errScenarioFlowProjection
	}
	for _, target := range targets {
		if _, exists := m.byID[target.ID]; target.ID == "" || !exists {
			return false, errScenarioFlowProjection
		}
		if _, effective := actions[target.ID]; effective && m.typeNames[target.ID] != "Actions::Action::done" {
			return true, nil
		}
	}
	return false, nil
}
