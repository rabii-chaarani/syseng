package artifactgeneration

import (
	"fmt"
	"maps"
	"slices"
)

func sourceGoImports(unit *sourceGoUnit) ([]string, error) {
	imports := make(map[string]string)
	for _, target := range sourceGoActiveReferences(unit) {
		if target.unit.directory == unit.directory {
			continue
		}
		importPath := unit.imports[target.unit.directory]
		if importPath == "" {
			return nil, fmt.Errorf("missing verified Go import for %s", target.evidence.QualifiedName)
		}
		imports[target.unit.packageName] = importPath
	}
	return slices.Sorted(maps.Values(imports)), nil
}
