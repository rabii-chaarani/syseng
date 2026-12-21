package modeladapter

import (
	"errors"
	"sort"
)

func structurePartDefinitions(elements []apiElement) ([]apiElement, error) {
	definitions := make([]apiElement, 0)
	seenNames := make(map[string]struct{})
	for _, element := range elements {
		if element.Type != "PartDefinition" || element.IsLibraryElement {
			continue
		}
		if element.ID == "" || element.QualifiedName == "" {
			return nil, errors.New("OpenSysML part definition identity was incomplete")
		}
		if _, duplicate := seenNames[element.QualifiedName]; duplicate {
			return nil, errors.New("OpenSysML part definition qualified name was duplicated")
		}
		seenNames[element.QualifiedName] = struct{}{}
		definitions = append(definitions, element)
	}
	sort.Slice(definitions, func(i, j int) bool {
		return definitions[i].QualifiedName < definitions[j].QualifiedName
	})
	return definitions, nil
}
