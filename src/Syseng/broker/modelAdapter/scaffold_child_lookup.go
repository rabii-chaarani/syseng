package modeladapter

import "fmt"

func (p *scaffoldProjector) resolveScaffoldReference(parent apiElement, reference apiReference) (apiElement, bool, error) {
	if reference.ID == "" {
		return apiElement{}, false, fmt.Errorf("effective PartUsage containment for %q contains an empty reference", parent.QualifiedName)
	}
	child, exists := p.byID[reference.ID]
	if !exists {
		if _, isLibrary := p.libraryID[reference.ID]; isLibrary {
			return apiElement{}, false, nil
		}
		return apiElement{}, false, fmt.Errorf("effective PartUsage containment for %q references missing evidence", parent.QualifiedName)
	}
	if child.Type != "PartUsage" || child.IsLibraryElement {
		return apiElement{}, false, nil
	}
	return child, true, nil
}
