package main

import (
	"encoding/json"
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

func assertLegacyProjectTasks(t *testing.T, output []byte) {
	t.Helper()
	var tasks map[string]map[string]json.RawMessage
	if err := json.Unmarshal(output, &tasks); err != nil {
		t.Fatal(err)
	}
	// Task keys are the legacy adapter's observable output contract.
	// The established UC02 Red task remains available to old callers.
	if _, found := tasks["Planning.UC02.red"]; !found {
		t.Fatalf("project omitted legacy Red task: %s", output)
	}
	// No receipt may appear when the payload has no native full task.
	if _, found := tasks[nativequalification.Targets[0].Receipt]; found {
		t.Fatalf("project added a receipt without a native full task: %s", output)
	}
}
