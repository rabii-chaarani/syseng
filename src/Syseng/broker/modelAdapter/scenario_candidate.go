package modeladapter

import "errors"

func (m *scenarioAPIModel) scenarioForElement(element apiElement) (resolvedScenario, bool, error) {
	switch element.Type {
	case "ActionDefinition":
		return actionDefinitionScenario(element)
	case "ActionUsage":
		return m.actionUsageScenario(element)
	default:
		return resolvedScenario{}, false, nil
	}
}

func actionDefinitionScenario(element apiElement) (resolvedScenario, bool, error) {
	if element.QualifiedName == "" {
		if element.Name != "" {
			return resolvedScenario{}, false, errors.New("OpenSysML scenario identity projection is incomplete")
		}
		return resolvedScenario{}, false, nil
	}
	if element.Name == "" {
		return resolvedScenario{}, false, errors.New("OpenSysML scenario identity projection is incomplete")
	}
	return resolvedScenario{identity: element.QualifiedName, action: element}, true, nil
}
