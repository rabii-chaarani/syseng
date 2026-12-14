package discovery

import (
	"strings"
)

func qualifiedOwner(owner []string) string {
	if len(owner) == 0 {
		return ""
	}
	for _, part := range owner {
		if !canonicalID(part) {
			return ""
		}
	}
	return strings.Join(owner, ".")
}
