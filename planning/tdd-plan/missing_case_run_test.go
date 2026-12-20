package main

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

type missingCaseRun struct {
	command *exec.Cmd
	output  string
}

// runMissingApprovedCase records both subprocess and destination for rejection checks.
func runMissingApprovedCase(t *testing.T) missingCaseRun {
	t.Helper()
	root := repositoryRoot(t)
	target := nativequalification.Targets[0]
	// Omit a pinned case so the CLI must stop before producing a plan.
	plan, scaffold := fixture(t, root, target, nativequalification.CaseIDs[0])
	architecture, tests := writeInputs(t, plan, scaffold)
	// The output path must remain absent when validation rejects this fixture.
	output := filepath.Join(t.TempDir(), "tdd.json")
	command := generatorCommand(root, architecture, tests, output)
	return missingCaseRun{command, output}
}
