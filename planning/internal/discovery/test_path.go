package discovery

import (
	"strings"
)

func joinedPath(path []string) string {
	if len(path) == 0 {
		return ""
	}
	for _, part := range path {
		if !canonicalID(part) || strings.ContainsAny(part, "/\\") || part == "." || part == ".." {
			return ""
		}
	}
	return strings.Join(path, "/")
}
