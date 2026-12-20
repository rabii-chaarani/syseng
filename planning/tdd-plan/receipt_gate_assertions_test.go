package main

import (
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/nativequalification"
)

// assertReceiptGate checks that the verifier result is a required acceptance gate.
func assertReceiptGate(t *testing.T, full, receipt decodedTDDTask, target nativequalification.Target) {
	t.Helper()
	if receipt.Phase != "verification" || receipt.Outcome != nativequalification.ReceiptOutcome {
		t.Fatalf("unexpected receipt task: %#v", receipt)
	}
	// The last prerequisite is the sequencing boundary before platform acceptance.
	if len(full.Prerequisites) == 0 || full.Prerequisites[len(full.Prerequisites)-1] != target.Receipt {
		t.Fatalf("full task does not depend on receipt: %#v", full.Prerequisites)
	}
	if full.Outcome != nativequalification.FullOutcome("Run the native platform acceptance checks.") {
		t.Fatalf("full task did not preserve its acceptance gate: %q", full.Outcome)
	}
}
