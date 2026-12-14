package modeladapter

import "fmt"

func (p *sourceGenerationProjector) indexSourceOwnership() error {
	for _, element := range p.model.elements {
		if element.IsLibraryElement || !isSourceGenerationUnit(element) {
			continue
		}
		path, err := p.sourcePath(element.ID)
		if err != nil {
			return fmt.Errorf("resolve source ownership for %s: %w", element.QualifiedName, err)
		}
		if path == "" {
			return fmt.Errorf("OpenSysML did not provide source ownership for %s", element.QualifiedName)
		}
		p.definitions[element.ID] = element
		p.sourceByID[element.ID] = path
	}
	return nil
}
