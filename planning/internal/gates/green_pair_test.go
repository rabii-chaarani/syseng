package gates

import (
	"os"
	"testing"
)

func TestValidateGreenMatchesRedAcceptanceAndTestExactly(t *testing.T) {
	red, artifacts := redFixture(t)
	green := greenFixture(t, artifacts)
	if err := Validate("green", encodeReceipt(t, green), encodeReceipt(t, red)); err != nil {
		t.Fatalf("valid paired Green receipt rejected: %v", err)
	}

	bad := cloneReceipt(t, green)
	bad["green"].(map[string]any)["test_command"] = "go test ./different"
	if err := Validate("green", encodeReceipt(t, bad), encodeReceipt(t, red)); err == nil {
		t.Fatal("Green accepted a different test command from Red")
	}

	bad = cloneReceipt(t, green)
	bad["green"].(map[string]any)["acceptance_id"] = "VC-OTHER"
	if err := Validate("green", encodeReceipt(t, bad), encodeReceipt(t, red)); err == nil {
		t.Fatal("Green accepted different acceptance criteria from Red")
	}
}

func TestValidateGreenRechecksFrozenRedArtifactBytes(t *testing.T) {
	red, artifacts := redFixture(t)
	green := greenFixture(t, artifacts)
	redRun := red["red"].(map[string]any)["run"].(map[string]any)["path"].(string)
	if err := os.WriteFile(redRun, []byte("rewritten historical run"), 0o600); err != nil {
		t.Fatalf("rewrite receipt fixture: %v", err)
	}
	if err := Validate("green", encodeReceipt(t, green), encodeReceipt(t, red)); err == nil {
		t.Fatal("Green accepted a Red receipt whose referenced historical artifact changed")
	}
}

func greenFixture(t *testing.T, prior map[string]any) map[string]any {
	t.Helper()
	receipt := commonReceipt("green", "task")
	changeSource(receipt)
	receipt["green"] = map[string]any{
		"acceptance_id": "VC-UC05-01", "acceptance": prior["acceptance"],
		"test_id": "TestApprovedAcceptance", "test_command": "go test ./src/broker -run TestApprovedAcceptance",
		"test_source": prior["test_source"], "result": "pass",
		"run":             writeArtifact(t, "green.log", "same acceptance test passed"),
		"required_checks": []any{map[string]any{"name": "focused acceptance", "result": "pass", "evidence": writeArtifact(t, "focused.log", "pass")}},
		"review":          map[string]any{"reviewer": "independent-reviewer", "independent": true, "result": "pass", "evidence": writeArtifact(t, "review.log", "independent review passed")},
	}
	return receipt
}
