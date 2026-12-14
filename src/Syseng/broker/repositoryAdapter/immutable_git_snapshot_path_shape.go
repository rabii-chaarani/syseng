package repositoryAdapter

import (
	"path"
	"path/filepath"
	"strings"
)

func invalidGitPathShape(relativePath string) bool {
	if relativePath == "" {
		return true
	}
	if strings.IndexByte(relativePath, 0) >= 0 || strings.Contains(relativePath, `\`) {
		return true
	}
	if strings.HasPrefix(relativePath, ":") || hasWindowsDrivePrefix(relativePath) {
		return true
	}
	if path.IsAbs(relativePath) || filepath.IsAbs(relativePath) {
		return true
	}
	return path.Clean(relativePath) != relativePath
}
