package artifactgeneration

func sourceGoSignature(declaration *sourceGoDeclaration) bool {
	if !sourceGoSymbol(declaration.name) || !supportedGoEntrySignature(declaration) {
		return false
	}
	if declaration.evidence.Kind != "ActionDefinition" && declaration.evidence.Kind != "CalculationDefinition" || len(declaration.evidence.Outputs) > 1 {
		return false
	}
	seen := make(map[string]struct{})
	inputs, ok := sourceGoParameters(declaration.evidence.Inputs, seen)
	if !ok {
		return false
	}
	declaration.inputs = inputs
	if len(declaration.evidence.Outputs) == 0 {
		return true
	}
	outputs, ok := sourceGoParameters(declaration.evidence.Outputs, seen)
	if !ok {
		return false
	}
	declaration.output = &outputs[0]
	return true
}
