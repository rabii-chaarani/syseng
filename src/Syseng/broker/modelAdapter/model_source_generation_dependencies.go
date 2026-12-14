package modeladapter

import "fmt"

func (p *sourceGenerationProjector) factElement(id string, facts *sourceGenerationFacts) (apiElement, error) {
	if element, exists := p.model.byID[id]; exists {
		return element, nil
	}
	if id != "" {
		facts.unresolved[id] = struct{}{}
	}
	return apiElement{}, fmt.Errorf("element %q is missing from the OpenSysML projection", id)
}

func (p *sourceGenerationProjector) addResolvedReference(id string, facts *sourceGenerationFacts) bool {
	element, err := p.factElement(id, facts)
	if err != nil {
		facts.gaps = appendUnique(facts.gaps, err.Error())
		return false
	}
	if element.IsLibraryElement {
		if element.QualifiedName != "" {
			facts.required[element.QualifiedName] = struct{}{}
			return true
		}
		return false
	}
	if definition := p.containingDefinition(element.ID); definition.ID != "" {
		facts.required[definition.QualifiedName] = struct{}{}
		facts.dependencies[definition.ID] = struct{}{}
		return true
	}
	return false
}
