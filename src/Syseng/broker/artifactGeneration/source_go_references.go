package artifactgeneration

import "maps"

func sourceGoActiveReferences(unit *sourceGoUnit) map[string]*sourceGoDeclaration {
	if unit.blocked {
		return nil
	}
	return sourceGoBodyReferences(unit)
}

func sourceGoBodyReferences(unit *sourceGoUnit) map[string]*sourceGoDeclaration {
	references := make(map[string]*sourceGoDeclaration)
	for _, declaration := range unit.declarations {
		if declaration.bodyReady {
			maps.Copy(references, declaration.refs)
		}
	}
	return references
}
