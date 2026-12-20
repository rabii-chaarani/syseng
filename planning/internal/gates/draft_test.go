package gates

import (
	"strings"
	"testing"
)

func TestValidateDraftDisclosesFindings(t *testing.T) {
	receipt := commonReceipt("draft", "stage")
	receipt["draft"] = map[string]any{
		"approved_base": strings.Repeat("d", 40), "changed_paths": []string{"src/example.go"},
		"diff":               writeArtifact(t, "draft.diff", "diff --git a/src/example.go"),
		"evidence":           []any{writeArtifact(t, "draft-test.log", "tests passed")},
		"findings_disclosed": true, "findings": []string{},
	}
	if err := Validate("draft", encodeReceipt(t, receipt), ""); err != nil {
		t.Fatalf("valid draft receipt rejected: %v", err)
	}
	receipt["draft"].(map[string]any)["findings_disclosed"] = false
	if err := Validate("draft", encodeReceipt(t, receipt), ""); err == nil {
		t.Fatal("draft with undisclosed findings was accepted")
	}
}
