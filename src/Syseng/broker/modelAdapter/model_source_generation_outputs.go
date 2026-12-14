package modeladapter

func (p *sourceGenerationProjector) sourceOutputs(definition apiElement) []apiReference {
	if definition.Type != "CalculationDefinition" {
		return definition.Output
	}
	// The inherited Evaluation result is an untyped API placeholder.
	outputs := make([]apiReference, 0, len(definition.Output))
	for _, ref := range definition.Output {
		output := p.model.byID[ref.ID]
		if output.IsLibraryElement && output.QualifiedName == "Performances::Evaluation::result" {
			continue
		}
		outputs = append(outputs, ref)
	}
	return outputs
}
