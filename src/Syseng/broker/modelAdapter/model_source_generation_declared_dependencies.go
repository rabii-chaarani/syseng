package modeladapter

func (p *sourceGenerationProjector) indexDeclaredDependencies() {
	for _, element := range p.model.elements {
		switch element.Type {
		case "Dependency":
			for _, client := range element.Client {
				p.recordDeclaredDependency(client.ID, element.Supplier)
			}
		case "Subclassification":
			p.recordDeclaredDependency(element.Specific.ID, []apiReference{element.General})
		}
	}
}

func (p *sourceGenerationProjector) recordDeclaredDependency(client string, suppliers []apiReference) {
	if owner := p.containingDefinition(client); owner.ID != "" {
		p.declaredDependencies[owner.ID] = append(p.declaredDependencies[owner.ID], suppliers...)
	}
}
