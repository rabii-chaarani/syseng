package main

import "testing"

// assertUnknownField protects forward-compatible architecture data.
func assertUnknownField(t *testing.T, path, taskName, field string) {
	t.Helper()
	task := rawTask(t, path, taskName)
	if _, exists := task[field]; !exists {
		t.Fatalf("task %s lost unknown field %s", taskName, field)
	}
}
