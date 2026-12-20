package gates

import "testing"

func TestValidateMergeRequiresPassingTraceability(t *testing.T) {
	receipt := commonReceipt("merge", "stage")
	check := func(name string) map[string]any {
		return map[string]any{"name": name, "result": "pass", "evidence": writeArtifact(t, name+".log", name+" pass")}
	}
	receipt["merge"] = map[string]any{
		"traceability": check("traceability"), "integration": check("integration"),
		"qualification": check("qualification"),
		"review":        map[string]any{"reviewer": "independent-reviewer", "independent": true, "result": "pass", "evidence": writeArtifact(t, "merge-review.log", "review pass")},
	}
	if err := Validate("merge", encodeReceipt(t, receipt), ""); err != nil {
		t.Fatalf("valid merge receipt rejected: %v", err)
	}
	receipt["merge"].(map[string]any)["traceability"].(map[string]any)["result"] = "fail"
	if err := Validate("merge", encodeReceipt(t, receipt), ""); err == nil {
		t.Fatal("merge with failed traceability was accepted")
	}
}
