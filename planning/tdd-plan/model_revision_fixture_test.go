package main

import (
	"os"
	"path/filepath"
	"testing"
)

// writeModelSource creates deterministic model inputs in the test's private root.
func writeModelSource(t *testing.T, root, relative, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relative))
	// Materialize the nested path so WalkDir observes component order naturally.
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
