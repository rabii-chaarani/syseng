package main

import "testing"

// A source-plan change must invalidate replay even when the scheduled plan
// hash still has its old value.
func TestSubtaskDigestAuthenticatesBasePlan(t *testing.T) {
	metadata := map[string]string{"model_revision": "model", "plan_sha256": "plan", "base_plan_sha256": "base"}
	before, err := taskSubtasksDigest(taskSubtaskPins(metadata), nil)
	requireSubtaskSuccess(t, err)
	metadata["base_plan_sha256"] = "changed"
	after, err := taskSubtasksDigest(taskSubtaskPins(metadata), nil)
	requireSubtaskSuccess(t, err)
	if before == after {
		t.Fatal("a changed source plan pin kept the amendment digest")
	}
}
