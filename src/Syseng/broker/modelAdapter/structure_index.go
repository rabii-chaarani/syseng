package modeladapter

import "errors"

func (export modelAPIExport) structureElementIndex() (map[string]apiElement, error) {
	byID := make(map[string]apiElement, len(export.elements)+len(export.libraryReferences))
	for _, group := range [][]apiElement{export.elements, export.libraryReferences} {
		for _, element := range group {
			if element.ID == "" || element.Type == "" {
				return nil, errors.New("OpenSysML structure element identity was incomplete")
			}
			if _, duplicate := byID[element.ID]; duplicate {
				return nil, errors.New("OpenSysML structure element identifier was duplicated")
			}
			byID[element.ID] = element
		}
	}
	return byID, nil
}
