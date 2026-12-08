package repositoryAdapter

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func symlinkModelInputEntry(path string) ([]modelInputSource, error) {
	if isModelSysMLPath(path) {
		return nil, fmt.Errorf("model source path %q is a symlink", path)
	}
	return nil, nil
}

func modelInputSourceEntry(path string, entry gitTreeEntry) ([]modelInputSource, error) {
	if !utf8.ValidString(path) {
		return nil, fmt.Errorf("model source path %q is not representable", path)
	}
	if _, err := validateGitRelativePath(path); err != nil {
		return nil, fmt.Errorf("model source path %q is not representable: %w", path, err)
	}
	return []modelInputSource{{path: path, entry: entry}}, nil
}

func isModelSysMLPath(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".sysml")
}
