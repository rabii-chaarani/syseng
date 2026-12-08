package modeladapter

import "strings"

type sourceGenerationProjector struct {
	model                *scenarioAPIModel
	root                 string
	inventory            map[string]string
	sourceByID           map[string]string
	onlySource           string
	definitions          map[string]apiElement
	declaredDependencies map[string][]apiReference
}

func newSourceGenerationProjector(root string, sources []string, model *scenarioAPIModel) (*sourceGenerationProjector, error) {
	projector := &sourceGenerationProjector{
		model: model, root: root, inventory: make(map[string]string, len(sources)),
		sourceByID:  make(map[string]string),
		definitions: make(map[string]apiElement), declaredDependencies: make(map[string][]apiReference),
	}
	if err := projector.recordInventory(sources); err != nil {
		return nil, err
	}
	if err := projector.indexSourceOwnership(); err != nil {
		return nil, err
	}
	projector.indexDeclaredDependencies()
	return projector, nil
}

func isSourceGenerationDefinition(element apiElement) bool {
	return strings.HasSuffix(element.Type, "Definition") && element.QualifiedName != ""
}

func isSourceGenerationUnit(element apiElement) bool {
	return isSourceGenerationDefinition(element) || (element.Type == "PartUsage" && element.QualifiedName != "")
}
