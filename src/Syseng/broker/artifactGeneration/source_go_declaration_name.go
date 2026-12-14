package artifactgeneration

import (
	"strings"
)

func sourceGoDeclarationName(unitName, declarationName string) (string, bool) {
	if declarationName != unitName && !strings.HasPrefix(declarationName, unitName+"::") {
		return "", false
	}
	segments, err := sourceGoQualifiedName(declarationName)
	if err != nil {
		return "", false
	}
	return segments[len(segments)-1], true
}
