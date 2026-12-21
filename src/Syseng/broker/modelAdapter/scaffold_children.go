package modeladapter

import (
	"fmt"
)

func (p *scaffoldProjector) children(parent apiElement) ([]apiElement, error) {
	if !hasCompletedProperty(parent, "usage") || parent.EffectiveUsage == nil {
		return nil, fmt.Errorf("effective PartUsage containment for %q is indeterminate", parent.QualifiedName)
	}
	children := make([]apiElement, 0)
	seen := make(map[string]struct{})
	for _, reference := range parent.EffectiveUsage {
		if err := p.addScaffoldChild(parent, reference, seen, &children); err != nil {
			return nil, err
		}
	}
	sortScaffoldUsages(children)
	return children, nil
}
