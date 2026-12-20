package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

func runLegacyProject(t *testing.T) []byte {
	t.Helper()
	root := repositoryRoot(t)
	plan, scaffold := fixture(t, root, nativequalification.Target{}, "")
	// Matching revisions keep the compatibility payload valid end to end.
	// An empty platform target leaves the legacy UC02 task without native work.
	// The scaffold still retains approved cases, isolating platform-task absence.
	// Keep subtasks disabled to match the established caller request.
	payload, err := json.Marshal(map[string]any{
		"plan": plan, "scaffold": scaffold, "componentSubtasks": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	// The project command consumes this public stdin payload.
	command := exec.Command("go", "run", "./planning/tdd-plan", "project")
	// Run from the checkout root because the CLI resolves repository inputs there.
	command.Dir = root
	command.Stdin = bytes.NewReader(payload)
	output, err := command.Output()
	if err != nil {
		t.Fatalf("project subcommand failed: %v", err)
	}
	return output
}
