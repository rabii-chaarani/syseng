package artifactgeneration

import (
	"path"
	"strings"
)

func sourceScriptRelativeImport(fromFile, toFile string) string {
	from := strings.Split(path.Dir(path.Clean(fromFile)), "/")
	to := strings.Split(path.Clean(toFile), "/")
	common := 0
	for common < len(from) && common < len(to) && from[common] == to[common] {
		common++
	}
	relative := make([]string, 0, len(from)-common+len(to)-common)
	for range len(from) - common {
		relative = append(relative, "..")
	}
	relative = append(relative, to[common:]...)
	result := strings.Join(relative, "/")
	if !strings.HasPrefix(result, ".") {
		result = "./" + result
	}
	return result
}
