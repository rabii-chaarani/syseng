package main

import (
	"os"
	"strings"
	"testing"
)

func assertMissingApprovedCaseRejected(t *testing.T, run missingCaseRun) {
	t.Helper()
	if result := run.command.Run(); result == nil {
		t.Fatal("expected missing approved case to reject the plan")
	}
	// Identify the reviewed UC02 case failure rather than any command error.
	if !strings.Contains(commandOutput(run.command), "verification case VC-UC02") {
		t.Fatalf("missing-case error did not identify the approved cases: %s", commandOutput(run.command))
	}
	// A rejected plan must not leave a partial output file.
	if _, err := os.Stat(run.output); !os.IsNotExist(err) {
		t.Fatalf("rejected plan created output: %v", err)
	}
}
