package artifactgeneration

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func sourcePortableIndexDeclaration(unit *sourcePortableUnit, evidence brokercontracts.SourceDeclaration) *sourcePortableDeclaration {
	identity := evidence.QualifiedName
	name, ok := sourcePortableDeclarationName(unit.evidence.QualifiedName, identity)
	if !ok {
		sourcePortableAddMissing(unit, "declaration is not under a valid unit: "+identity)
		return nil
	}
	declaration := &sourcePortableDeclaration{evidence: evidence, unit: unit, name: name}
	if !sourcePortableSignature(declaration) {
		sourcePortableAddMissing(unit, "unsupported portable signature: "+identity)
		return nil
	}
	return declaration
}

func sourcePortableSignature(declaration *sourcePortableDeclaration) bool {
	evidence := declaration.evidence
	if len(evidence.Outputs) > 1 || (evidence.Kind != "ActionDefinition" && evidence.Kind != "CalculationDefinition") {
		return false
	}
	seen := make(map[string]struct{})
	inputs, ok := sourcePortableParameters(evidence.Inputs, seen)
	if !ok {
		return false
	}
	outputs, ok := sourcePortableParameters(evidence.Outputs, seen)
	if !ok {
		return false
	}
	declaration.inputs = inputs
	if len(outputs) == 1 {
		declaration.output = &outputs[0]
	}
	return true
}
