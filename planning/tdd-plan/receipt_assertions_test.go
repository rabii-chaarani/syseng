package main

import "testing"

// assertNativeReceipt keeps receipt, trace, scope, and execution evidence checks together.
func assertNativeReceipt(t *testing.T, run nativePlanRun) {
	t.Helper()
	receipt := run.plan.Tasks[run.target.Receipt]
	full := run.plan.Tasks[run.target.Full]
	// These groups cover the gate, model links, work scope, and evidence record.
	assertReceiptGate(t, full, receipt, run.target)
	assertReceiptTraces(t, receipt)
	assertReceiptScope(t, run)
	assertUnknownField(t, run.output, run.target.Full, "futureField")
	assertEvidence(t, run.evidence)
}
