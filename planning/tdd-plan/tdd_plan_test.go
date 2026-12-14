package main

import "testing"

// TestNativeReceiptIsGeneratedByOpenSysML covers a receipt built from pinned
// cases and the real model snapshot, so evidence cannot drift with fixture data.
func TestNativeReceiptIsGeneratedByOpenSysML(t *testing.T) {
	run := generateNativePlan(t)
	assertNativeReceipt(t, run)
	if len(run.plan.BehaviorObligations) == 0 {
		t.Fatal("generated plan omitted model-backed behavior obligations")
	}
	found := false
	for _, obligation := range run.plan.BehaviorObligations {
		if obligation.ID == "Behavior.VC-UC02-10" && obligation.Parent == "Planning.UC02" &&
			equalStrings(obligation.Cases, []string{"VC-UC02-10"}) {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("generated plan omitted the Planning Green's VC-UC02-10 behavior obligation")
	}
}
