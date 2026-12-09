package artifactgeneration

import "strings"

func sourcePortableAncestry(owners, parent []string) bool {
	if len(owners) != len(parent) {
		return false
	}
	for index, owner := range owners {
		if owner != parent[index] && owner != strings.Join(parent[:index+1], "::") {
			return false
		}
	}
	return true
}

func sourcePortableDeclarationName(unitName, declarationName string) (string, bool) {
	if unitName == declarationName {
		segments, err := sourcePortableQualifiedName(declarationName)
		if err != nil {
			return "", false
		}
		return segments[len(segments)-1], true
	}
	child, direct := strings.CutPrefix(declarationName, unitName+"::")
	return child, direct && sourcePortableIdentifier(child)
}
