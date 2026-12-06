package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// writeJSON stores the same JSON form the subprocess reads from disk.
func writeJSON(t *testing.T, directory, name string, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, name)
	// Keep temporary command inputs private to the test run.
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
