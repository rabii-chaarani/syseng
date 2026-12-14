package gates

import "testing"

func TestValidateReleaseRequiresProductionAndPlatformEvidence(t *testing.T) {
	receipt := commonReceipt("release", "stage")
	receipt["release"] = map[string]any{
		"production": map[string]any{"name": "deployment", "result": "pass", "evidence": writeArtifact(t, "production.log", "deployed")},
		"platform":   map[string]any{"name": "native qualification", "result": "pass", "evidence": writeArtifact(t, "platform.log", "qualified")},
	}
	if err := Validate("release", encodeReceipt(t, receipt), ""); err != nil {
		t.Fatalf("valid release receipt rejected: %v", err)
	}
	delete(receipt["release"].(map[string]any), "platform")
	if err := Validate("release", encodeReceipt(t, receipt), ""); err == nil {
		t.Fatal("release without platform evidence was accepted")
	}
}
