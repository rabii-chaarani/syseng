package modeladapter

func (p *scaffoldProjector) roots() ([]apiElement, error) {
	var roots []apiElement
	for _, element := range p.byID {
		root, include, err := p.rootCandidate(element)
		if err != nil {
			return nil, err
		}
		if include {
			roots = append(roots, root)
		}
	}
	sortScaffoldUsages(roots)
	return roots, nil
}
