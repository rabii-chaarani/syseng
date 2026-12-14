package main

import (
	"path/filepath"
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

type nativePlanRun struct {
	target   nativequalification.Target
	plan     decodedTDDPlan
	output   string
	evidence string
}

// generateNativePlan exercises the same public CLI that produces operator plans.
func generateNativePlan(t *testing.T) nativePlanRun {
	t.Helper()
	root := repositoryRoot(t)
	// Pin one reviewed platform so the test checks a stable receipt contract.
	target := nativequalification.Targets[0]
	// Use the current model hash so source drift invalidates stale inputs.
	plan, scaffold := fixture(t, root, target, "")
	architecture, tests := writeInputs(t, plan, scaffold)
	output := filepath.Join(t.TempDir(), "tdd.json")
	evidence := t.TempDir()
	// Capture OpenSysML execution evidence for the generated receipt.
	t.Setenv("SYSENG_VERIFICATION_EVIDENCE_DIR", evidence)
	runGenerator(t, root, architecture, tests, output)
	return nativePlanRun{target, readPlan(t, output), output, evidence}
}
