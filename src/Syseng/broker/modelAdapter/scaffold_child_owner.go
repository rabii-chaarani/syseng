package modeladapter

import "fmt"

func (p *scaffoldProjector) validateScaffoldChildOwner(parent, child apiElement) error {
	if child.Owner.ID == "" {
		return fmt.Errorf("effective PartUsage %q has no owner", child.QualifiedName)
	}
	owner, exists := p.byID[child.Owner.ID]
	if !exists {
		return fmt.Errorf("effective PartUsage %q has a missing owner", child.QualifiedName)
	}
	switch owner.Type {
	case "PartDefinition":
		return nil
	case "PartUsage":
		if owner.ID == parent.ID {
			return nil
		}
		return fmt.Errorf("effective PartUsage %q has an ambiguous containing usage", child.QualifiedName)
	default:
		return fmt.Errorf("effective PartUsage %q has a non-component owner", child.QualifiedName)
	}
}
