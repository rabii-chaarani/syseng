package modeladapter

import "errors"

func newScenarioAPIModel(export modelAPIExport) (*scenarioAPIModel, error) {
	model := &scenarioAPIModel{
		elements:          export.elements,
		byID:              make(map[string]apiElement, len(export.elements)),
		typeNames:         make(map[string]string, len(export.libraryReferences)),
		scenariosByName:   make(map[string][]resolvedScenario),
		scenariosByQName:  make(map[string][]resolvedScenario),
		projectionByName:  make(map[string]error),
		projectionByQName: make(map[string]error),
	}
	for _, element := range export.elements {
		if element.Type == "" || element.ID == "" {
			return nil, errors.New("OpenSysML scenario identity projection is incomplete")
		}
		model.byID[element.ID] = element
		if element.QualifiedName != "" {
			model.typeNames[element.ID] = element.QualifiedName
		}
	}
	for _, element := range export.libraryReferences {
		if element.ID != "" && element.QualifiedName != "" {
			if _, exists := model.byID[element.ID]; !exists {
				model.byID[element.ID] = element
			}
			model.typeNames[element.ID] = element.QualifiedName
		}
	}
	model.indexScenarios()
	return model, nil
}
