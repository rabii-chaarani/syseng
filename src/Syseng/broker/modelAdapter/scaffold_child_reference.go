package modeladapter

import "fmt"

func (p *scaffoldProjector) addScaffoldChild(parent apiElement, reference apiReference, seen map[string]struct{}, children *[]apiElement) error {
	child, include, err := p.resolveScaffoldReference(parent, reference)
	if err != nil || !include {
		return err
	}
	if child.ID == parent.ID {
		return fmt.Errorf("effective PartUsage containment for %q includes itself", parent.QualifiedName)
	}
	if _, duplicate := seen[child.ID]; duplicate {
		return nil
	}
	if err := p.validateScaffoldChildOwner(parent, child); err != nil {
		return err
	}
	include, err = compositeScaffoldChild(child)
	if err != nil {
		return err
	}
	seen[child.ID] = struct{}{}
	if include {
		*children = append(*children, child)
	}
	return nil
}
