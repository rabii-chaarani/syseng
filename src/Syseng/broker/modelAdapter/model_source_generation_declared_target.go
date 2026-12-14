package modeladapter

func (p *sourceGenerationProjector) addDeclaredDependency(id string, facts *sourceGenerationFacts) {
	if p.addResolvedReference(id, facts) {
		return
	}
	element := p.model.byID[id]
	if element.ID != "" {
		name := element.QualifiedName
		if name == "" {
			name = id
		}
		facts.unresolved[name] = struct{}{}
	}
	facts.gaps = appendUnique(facts.gaps, "declared dependency has no attributable generation unit")
}

func (p *sourceGenerationProjector) addDeclaredDependencies(definition apiElement, facts *sourceGenerationFacts) {
	if definition.Type == "PartUsage" && len(definition.TypedBy) != 0 {
		p.addTypeReferences(definition.TypedBy, facts)
	}
	for _, dependency := range p.declaredDependencies[definition.ID] {
		p.addDeclaredDependency(dependency.ID, facts)
	}
}
