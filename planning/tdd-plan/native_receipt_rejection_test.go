package main

import "testing"

// TestNativeReceiptRejectsMissingApprovedCase keeps incomplete receipts from
// reaching OpenSysML or creating a generated plan.
func TestNativeReceiptRejectsMissingApprovedCase(t *testing.T) {
	assertMissingApprovedCaseRejected(t, runMissingApprovedCase(t))
}
