package main

import (
	"bytes"
	"testing"
)

// runGenerator reports complete stderr so public CLI failures remain diagnosable.
func runGenerator(t *testing.T, root, architecture, scaffold, output string) {
	t.Helper()
	command := generatorCommand(root, architecture, scaffold, output)
	var stderr bytes.Buffer
	// Keep stdout attached to the command for tests that inspect either stream.
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("generator failed: %v\n%s", err, stderr.String())
	}
}
