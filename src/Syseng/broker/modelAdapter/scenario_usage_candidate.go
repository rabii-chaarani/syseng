package modeladapter

import "errors"

func (m *scenarioAPIModel) actionUsageScenario(element apiElement) (resolvedScenario, bool, error) {
	if element.QualifiedName == "" || element.Name == "" {
		return resolvedScenario{}, false, errors.New("OpenSysML scenario identity projection is incomplete")
	}
	selected := resolvedScenario{identity: element.QualifiedName, action: element}
	if len(element.ActionDefinition) == 0 && len(element.NestedConnection) > 0 {
		return selected, true, nil
	}
	if len(element.ActionDefinition) != 1 || element.ActionDefinition[0].ID == "" {
		return resolvedScenario{}, false, errors.New("OpenSysML scenario identity projection is incomplete")
	}
	definition, ok := m.byID[element.ActionDefinition[0].ID]
	if !ok || definition.Type != "ActionDefinition" || definition.QualifiedName == "" {
		return resolvedScenario{}, false, errors.New("OpenSysML scenario identity projection is incomplete")
	}
	return selected, true, nil
}
