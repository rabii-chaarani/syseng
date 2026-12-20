package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCommandRootUsesCheckoutWorkingDirectory protects the CLI's default root
// when callers invoke it from a nested repository directory.
func TestCommandRootUsesCheckoutWorkingDirectory(t *testing.T) {
	root := repositoryRoot(t)
	current, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(current)
	// The ledger directory is a real nested working directory used by operators.
	if err := os.Chdir(filepath.Join(root, "planning", "task-ledger")); err != nil {
		t.Fatal(err)
	}
	actual, err := commandRoot("")
	if err != nil || actual != root {
		t.Fatalf("command root = %q, want %q (err=%v)", actual, root, err)
	}
}
