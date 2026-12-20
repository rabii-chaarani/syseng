package gates

import "testing"

func TestValidateVerificationRequiresPassingBoundaryObservation(t *testing.T) {
	receipt := commonReceipt("verification", "task")
	receipt["verification"] = map[string]any{
		"case_id": "VC-UC05-01", "boundary": "broker integration", "result": "pass",
		"expected": "source generated", "observed": "source generated",
		"evidence": writeArtifact(t, "verification.log", "boundary pass"),
	}
	if err := Validate("verification", encodeReceipt(t, receipt), ""); err != nil {
		t.Fatalf("valid verification receipt rejected: %v", err)
	}
	receipt["verification"].(map[string]any)["boundary"] = ""
	if err := Validate("verification", encodeReceipt(t, receipt), ""); err == nil {
		t.Fatal("verification without a required boundary was accepted")
	}
}
