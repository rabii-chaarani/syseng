package main

import (
	"strings"
	"testing"
)

// assertEvidence ties a successful receipt to the retained native run record.
func assertEvidence(t *testing.T, directory string) {
	t.Helper()
	evidence := readNativeEvidence(t, directory)
	// Fixture identity, success status, and command preserve execution provenance.
	if evidence.Exit != 0 || !strings.Contains(evidence.Fixture, "SysengTDDPlan") || len(evidence.Command) == 0 {
		t.Fatalf("incomplete OpenSysML evidence: %#v", evidence)
	}
}
