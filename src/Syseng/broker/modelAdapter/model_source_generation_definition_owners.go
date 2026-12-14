package modeladapter

func (p *sourceGenerationProjector) containingDefinition(id string) apiElement {
	seen := make(map[string]struct{})
	for id != "" {
		if _, exists := seen[id]; exists {
			return apiElement{}
		}
		seen[id] = struct{}{}
		if definition, exists := p.definitions[id]; exists {
			return definition
		}
		id = p.model.byID[id].Owner.ID
	}
	return apiElement{}
}
