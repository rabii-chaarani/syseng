package modeladapter

import "errors"

func (p *scaffoldProjector) hasPackageOwner(element apiElement) (bool, error) {
	if element.Owner.ID == "" {
		return false, errors.New("OpenSysML PartUsage ownership is indeterminate")
	}
	owner, exists := p.byID[element.Owner.ID]
	if !exists {
		if _, isLibrary := p.libraryID[element.Owner.ID]; isLibrary {
			return false, nil
		}
		return false, errors.New("OpenSysML PartUsage owner is missing from the resolved export")
	}
	return owner.Type == "Package" || owner.Type == "Namespace", nil
}
