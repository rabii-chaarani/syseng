package artifactgeneration

import (
	"path"
	"slices"
	"strings"
)

func (unit *sourcePortableUnit) outputPath(extension string) string {
	if unit == nil || len(unit.pathSegments) == 0 || !strings.HasPrefix(extension, ".") || strings.ContainsAny(extension, "/\\") {
		return ""
	}
	segments := slices.Clone(unit.pathSegments)
	segments[len(segments)-1] += extension
	return path.Join(segments...)
}
