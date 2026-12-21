package modeladapter

func (p *scaffoldProjector) rootCandidate(element apiElement) (apiElement, bool, error) {
	if element.Type != "PartUsage" || element.IsLibraryElement {
		return apiElement{}, false, nil
	}
	root, err := p.hasPackageOwner(element)
	if err != nil {
		return apiElement{}, false, err
	}
	if !root {
		return apiElement{}, false, nil
	}
	if err := validateScaffoldRoot(element); err != nil {
		return apiElement{}, false, err
	}
	return element, true, nil
}
