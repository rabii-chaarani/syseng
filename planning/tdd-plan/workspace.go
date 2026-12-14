// Resolve the workspace at invocation time. A delivered binary can outlive
// the temporary checkout used to compile it. The compatibility launcher
// passes its own root explicitly, while the direct command can be run from
// a directory within the checkout that contains the approved model.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// commandRoot resolves the workspace from the caller's checkout, never source paths.
func commandRoot(requested string) (string, error) {
	if requested != "" {
		return filepath.Abs(requested)
	}
	return findModuleRoot()
}

// findModuleRoot walks up from the process directory for a portable built binary.
func findModuleRoot() (string, error) {
	current, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for directory := current; ; directory = filepath.Dir(directory) {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", fmt.Errorf("cannot find syseng workspace root")
		}
	}
}
