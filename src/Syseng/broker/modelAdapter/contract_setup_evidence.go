package modeladapter

func hasExecutableModelEvidence(projector *sourceGenerationProjector, model *scenarioAPIModel, definition apiElement) bool {
	for _, element := range model.elements {
		if element.IsLibraryElement || element.ID == definition.ID {
			continue
		}
		if owner := projector.containingDefinition(element.ID); owner.ID != definition.ID {
			continue
		}
		if contractBehavior(element.Type) {
			return true
		}
	}
	return false
}

func contractBehavior(kind string) bool {
	return isImperativeAPIType(kind) || kind == "FeatureValue" || kind == "ResultExpressionMembership" || kind == "CalculationUsage"
}
