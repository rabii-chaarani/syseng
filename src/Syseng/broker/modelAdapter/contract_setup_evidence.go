package modeladapter

func hasExecutableModelEvidence(projector *sourceGenerationProjector, model *scenarioAPIModel, definition apiElement) bool {
	for _, element := range model.elements {
		if element.IsLibraryElement || element.ID == definition.ID {
			continue
		}
		if owner := projector.containingDefinition(element.ID); owner.ID != definition.ID {
			continue
		}
		if isImperativeAPIType(element.Type) || element.Type == "FeatureValue" || element.Type == "ResultExpressionMembership" {
			return true
		}
	}
	return false
}
