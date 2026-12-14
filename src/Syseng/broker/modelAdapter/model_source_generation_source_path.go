package modeladapter

import "errors"

func (p *sourceGenerationProjector) sourcePath(id string) (string, error) {
	seen := make(map[string]struct{})
	for id != "" {
		if _, exists := seen[id]; exists {
			return "", errors.New("OpenSysML source ownership contains an owner cycle")
		}
		seen[id] = struct{}{}
		element, exists := p.model.byID[id]
		if !exists || element.IsLibraryElement {
			return "", nil
		}
		if element.SourceDocument != "" {
			return p.sourceDocumentPath(element.SourceDocument)
		}
		id = element.Owner.ID
	}
	// OpenSysML omits document metadata for a single input.
	return p.onlySource, nil
}
