package artifactgeneration

import (
	"fmt"
	"strings"
)

func sourceScriptImportLocalName(target *sourcePortableDeclaration, sameNameCount int, used map[string]bool) (string, error) {
	if !sourceScriptIdentifier(target.name) {
		return "", fmt.Errorf("unsupported imported script name %q", target.name)
	}
	if sameNameCount == 1 && !used[target.name] {
		return target.name, nil
	}
	base := target.name + "_" + strings.Join(target.unit.pathSegments, "_")
	if !sourceScriptIdentifier(base) {
		return "", fmt.Errorf("cannot name imported script definition %q", target.evidence.QualifiedName)
	}
	name := base
	for suffix := 2; used[name]; suffix++ {
		name = fmt.Sprintf("%s_%d", base, suffix)
	}
	return name, nil
}
