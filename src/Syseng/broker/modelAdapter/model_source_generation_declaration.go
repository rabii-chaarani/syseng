package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func (p *sourceGenerationProjector) projectDeclaration(definition apiElement, facts *sourceGenerationFacts) (*contracts.SourceDeclaration, []string) {
	definition.Output = p.sourceOutputs(definition)
	inputs, inputGaps := p.projectParameters(definition.Input, "in", facts)
	outputs, outputGaps := p.projectParameters(definition.Output, "out", facts)
	declaration := contracts.SourceDeclaration{
		QualifiedName: definition.QualifiedName, Kind: definition.Type, Inputs: inputs, Outputs: outputs,
	}
	gaps := appendUniqueStrings(inputGaps, outputGaps)
	if len(definition.Input) == 0 && len(definition.Output) == 0 && p.hasDeclaredParameters(definition) {
		gaps = appendUnique(gaps, "OpenSysML omitted the ordered declaration signature")
	}
	hasSignature := len(gaps) == 0
	if definition.Type == "ActionDefinition" {
		gaps = appendUnique(gaps, "ActionDefinition behavior is imperative and is not represented by a source expression")
	} else {
		declaration.Body, gaps = p.projectBody(definition, facts, gaps)
	}
	if !hasSignature {
		return nil, gaps
	}
	return &declaration, gaps
}

func (p *sourceGenerationProjector) hasDeclaredParameters(definition apiElement) bool {
	for _, relationship := range definition.OwnedRelationship {
		memberID := p.model.byID[relationship.ID].MemberElement.ID
		switch p.model.byID[memberID].Direction {
		case "in", "out", "inout":
			return true
		}
	}
	return false
}
