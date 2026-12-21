package modeladapter

import "errors"

func newScaffoldProjector(export modelAPIExport) (*scaffoldProjector, error) {
	projector := &scaffoldProjector{
		byID:      make(map[string]apiElement, len(export.elements)),
		libraryID: make(map[string]struct{}, len(export.libraryReferences)),
	}
	for _, element := range export.elements {
		if err := projector.addModelElement(element); err != nil {
			return nil, err
		}
	}
	for _, element := range export.libraryReferences {
		if element.ID != "" {
			projector.libraryID[element.ID] = struct{}{}
		}
	}
	return projector, nil
}

func (p *scaffoldProjector) addModelElement(element apiElement) error {
	if element.ID == "" {
		if element.Type == "PartUsage" || element.Type == "PartDefinition" {
			return errors.New("OpenSysML part evidence has no stable identifier")
		}
		return nil
	}
	if _, exists := p.byID[element.ID]; exists {
		return errors.New("OpenSysML part evidence has an ambiguous identifier")
	}
	p.byID[element.ID] = element
	return nil
}
