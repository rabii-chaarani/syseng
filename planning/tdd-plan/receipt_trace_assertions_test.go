package main

import (
	"encoding/json"
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

// assertReceiptTraces checks the platform and UC02 design links plus pinned cases.
func assertReceiptTraces(t *testing.T, receipt decodedTDDTask) {
	t.Helper()
	var model []string
	// Decode raw output to check the exact trace names emitted by the CLI.
	if err := json.Unmarshal(receipt.Model, &model); err != nil || !equalStrings(model, []string{
		"Architecture::MacOSAppleSilicon", "SysengRequirements::UC02",
	}) {
		t.Fatalf("receipt did not retain platform and UC02 traces: %s err=%v", receipt.Model, err)
	}
	if got := caseIDs(t, receipt.VerificationTests); !equalStrings(got, nativequalification.CaseIDs) {
		t.Fatalf("receipt cases differ from pinned cases: %v", got)
	}
}
