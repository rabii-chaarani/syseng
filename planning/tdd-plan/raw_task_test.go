package main

import (
	"encoding/json"
	"os"
	"testing"
)

// rawTask leaves architecture fields uninterpreted so unknown data stays observable.
func rawTask(t *testing.T, path, taskName string) map[string]json.RawMessage {
	t.Helper()
	// Reading bytes preserves fields the typed plan decoder does not know.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var plan struct {
		Tasks map[string]json.RawMessage `json:"tasks"`
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatal(err)
	}
	// Keep task metadata raw to expose forward-compatible fields.
	// Decode only the selected task; other plan fields do not affect this check.
	var task map[string]json.RawMessage
	if err := json.Unmarshal(plan.Tasks[taskName], &task); err != nil {
		t.Fatal(err)
	}
	return task
}
