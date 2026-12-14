package repositoryAdapter

import (
	"fmt"
	"io/fs"
	"strings"
)

func validateGitRelativePath(relativePath string) ([]string, error) {
	if invalidGitPathShape(relativePath) {
		return nil, fmt.Errorf("invalid or confined repository path %q: %w", relativePath, fs.ErrInvalid)
	}
	components := strings.Split(relativePath, "/")
	if invalidGitPathComponents(components) {
		return nil, fmt.Errorf("invalid or confined repository path %q: %w", relativePath, fs.ErrInvalid)
	}
	return components, nil
}

func invalidGitPathComponents(components []string) bool {
	for _, component := range components {
		if component == "" || component == "." || component == ".." {
			return true
		}
	}
	return false
}
