package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

var sourceGenerationKinds = map[string]string{
	"CalculationDefinition": "calculation",
	"PartDefinition":        "part",
	"ActionDefinition":      "action",
}

func (p *sourceGenerationProjector) projectDefinition(definition apiElement) (contracts.SourceGenerationUnit, []string) {
	facts := newSourceGenerationFacts(definition.ID)
	p.addDeclaredDependencies(definition, &facts)
	kind, supported := sourceGenerationKinds[definition.Type]
	if !supported {
		return p.sourceUnit(definition, nil, facts, []string{"unsupported source declaration kind: " + definition.Type})
	}
	declaration, gaps := p.projectDeclaration(definition, kind, &facts)
	return p.sourceUnit(definition, declaration, facts, gaps)
}

func (p *sourceGenerationProjector) sourceUnit(definition apiElement, declaration *contracts.SourceDeclaration, facts sourceGenerationFacts, gaps []string) (contracts.SourceGenerationUnit, []string) {
	unit := contracts.SourceGenerationUnit{
		QualifiedName: definition.QualifiedName, OwningNamespaces: p.owningNamespaces(definition),
		Declarations: []contracts.SourceDeclaration{}, UnresolvedDependencies: sortedSourceGenerationKeys(facts.unresolved),
		Gaps: appendUniqueStrings(facts.gaps, gaps),
	}
	if declaration != nil {
		declaration.RequiredDefinitions = sortedSourceGenerationKeys(facts.required)
		unit.Declarations = append(unit.Declarations, *declaration)
	}
	return unit, sortedSourceGenerationKeys(facts.dependencies)
}
