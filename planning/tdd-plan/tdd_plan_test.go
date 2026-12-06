package main

import "testing"

// TestNativeReceiptIsGeneratedByOpenSysML covers a receipt built from pinned
// cases and the real model snapshot, so evidence cannot drift with fixture data.
func TestNativeReceiptIsGeneratedByOpenSysML(t *testing.T) {
	assertNativeReceipt(t, generateNativePlan(t))
}
