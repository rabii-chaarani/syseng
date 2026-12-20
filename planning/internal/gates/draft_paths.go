package gates

import (
	"fmt"
	"path/filepath"
	"strings"
)

func validateDraftPaths(paths []string) error {
	if len(paths) == 0 {
		return fmt.Errorf("draft evidence requires a scoped diff path list")
	}
	seen := make(map[string]bool, len(paths))
	for _, changed := range paths {
		if !cleanRepositoryPath(changed) {
			return fmt.Errorf("draft changed path %q must be a clean repository-relative path", changed)
		}
		if seen[changed] {
			return fmt.Errorf("draft changed path %q is duplicated", changed)
		}
		seen[changed] = true
	}
	return nil
}

func cleanRepositoryPath(path string) bool {
	clean := filepath.ToSlash(filepath.Clean(path))
	return clean == path && !filepath.IsAbs(path) && clean != "." && clean != ".." && !strings.HasPrefix(clean, "../")
}
