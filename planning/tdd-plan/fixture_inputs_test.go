package main

import "testing"

// writeInputs mirrors the two JSON files accepted by the public generator command.
func writeInputs(t *testing.T, plan, scaffold map[string]any) (string, string) {
	t.Helper()
	directory := t.TempDir()
	return writeJSON(t, directory, "architecture.json", plan),
		writeJSON(t, directory, "scaffold.json", scaffold)
}
