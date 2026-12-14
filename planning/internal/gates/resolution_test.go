package gates

import "testing"

func TestValidateResolutionRequiresTargetSpecificProof(t *testing.T) {
	receipt := commonReceipt("resolution", "task")
	receipt["resolution"] = map[string]any{
		"target": "issue-123", "method": "independent reproducer", "result": "pass",
		"claim":    "reported defect no longer reproduces",
		"evidence": writeArtifact(t, "resolution.log", "reproduced target"),
	}
	if err := Validate("resolution", encodeReceipt(t, receipt), ""); err != nil {
		t.Fatalf("valid resolution receipt rejected: %v", err)
	}
	receipt["resolution"].(map[string]any)["target"] = ""
	if err := Validate("resolution", encodeReceipt(t, receipt), ""); err == nil {
		t.Fatal("untargeted external resolution was accepted")
	}
}
