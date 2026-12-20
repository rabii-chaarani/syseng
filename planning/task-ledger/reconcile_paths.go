package main

import (
	"strings"
)

func matchesScope(path, group, prefix string) bool {
	lower := "/" + strings.ToLower(path) + "/"
	if strings.Contains(lower, "/"+strings.ToLower(group)+"/") {
		return true
	}
	if prefix != "" && (strings.HasPrefix(path, prefix) || strings.HasPrefix(path, strings.Replace(prefix, "src/", "tests/", 1))) {
		return true
	}
	for _, shared := range []string{"model/", "go.", "src/Syseng/modelruntime/", "src/Syseng/modelvalue/"} {
		if strings.HasPrefix(path, shared) {
			return true
		}
	}
	return false
}
