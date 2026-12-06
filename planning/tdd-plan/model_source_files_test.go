package main

import (
	"path/filepath"
	"testing"
)

// modelSourceFiles locates the model tree before its files are fingerprinted.
func modelSourceFiles(t *testing.T, root string) []string {
	t.Helper()
	return walkModelSourceFiles(t, filepath.Join(root, "model"))
}
