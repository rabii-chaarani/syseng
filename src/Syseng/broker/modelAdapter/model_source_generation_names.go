package modeladapter

import "slices"

func (p *sourceGenerationProjector) owningNamespaces(definition apiElement) []string {
	var names []string
	seen := make(map[string]struct{})
	for id := definition.Owner.ID; id != ""; {
		if _, exists := seen[id]; exists {
			break
		}
		seen[id] = struct{}{}
		owner := p.model.byID[id]
		if name := sourceNamespaceName(owner); name != "" {
			names = append(names, name)
		}
		id = owner.Owner.ID
	}
	slices.Reverse(names)
	return names
}

func sourceNamespaceName(owner apiElement) string {
	if owner.Type == "Package" || owner.Type == "Namespace" {
		return owner.QualifiedName
	}
	return ""
}
