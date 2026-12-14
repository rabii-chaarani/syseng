package gates

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateRedRequiresExpectedFailureAndIntactArtifacts(t *testing.T) {
	receipt, _ := redFixture(t)
	if err := Validate("red", encodeReceipt(t, receipt), ""); err != nil {
		t.Fatalf("valid expected-failure Red receipt rejected: %v", err)
	}

	bad := cloneReceipt(t, receipt)
	bad["red"].(map[string]any)["failure_class"] = "unexpected"
	if err := Validate("red", encodeReceipt(t, bad), ""); err == nil {
		t.Fatal("unexpected failure was accepted as Red")
	}

	bad = cloneReceipt(t, receipt)
	bad["red"].(map[string]any)["run"].(map[string]any)["sha256"] = strings.Repeat("0", 64)
	if err := Validate("red", encodeReceipt(t, bad), ""); err == nil {
		t.Fatal("Red accepted an artifact whose local bytes do not match its digest")
	}
}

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

	bad = cloneReceipt(t, green)
	bad["green"].(map[string]any)["review"].(map[string]any)["independent"] = false
	if err := Validate("green", encodeReceipt(t, bad), encodeReceipt(t, red)); err == nil {
		t.Fatal("Green accepted a non-independent review")
	}

	bad = cloneReceipt(t, green)
	bad["green"].(map[string]any)["required_checks"].([]any)[0].(map[string]any)["result"] = "fail"
	if err := Validate("green", encodeReceipt(t, bad), encodeReceipt(t, red)); err == nil {
		t.Fatal("Green accepted a failed required check")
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

func TestValidateOtherPhaseSpecificEvidence(t *testing.T) {
	t.Run("verification requires a passing boundary observation", func(t *testing.T) {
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
	})

	t.Run("resolution requires target-specific proof", func(t *testing.T) {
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
	})

	t.Run("draft binds approved base, scoped diff, and disclosed findings", func(t *testing.T) {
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
	})

	t.Run("merge requires traceability integration qualification and independent review", func(t *testing.T) {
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
	})

	t.Run("release requires production and platform evidence", func(t *testing.T) {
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
	})
}

func TestValidateRejectsPhaseScopeMismatchAndUnknownFields(t *testing.T) {
	receipt, _ := redFixture(t)
	if err := Validate("green", encodeReceipt(t, receipt), ""); err == nil {
		t.Fatal("wrong requested phase was accepted")
	}
	if err := Validate("red", encodeReceipt(t, receipt), encodeReceipt(t, receipt)); err == nil {
		t.Fatal("Red accepted an irrelevant paired receipt")
	}

	bad := cloneReceipt(t, receipt)
	bad["unrecognized"] = true
	if err := Validate("red", encodeReceipt(t, bad), ""); err == nil {
		t.Fatal("unknown evidence fields were silently accepted")
	}

	bad = cloneReceipt(t, receipt)
	bad["scope"].(map[string]any)["kind"] = "repository"
	if err := Validate("red", encodeReceipt(t, bad), ""); err == nil {
		t.Fatal("unsupported evidence scope was accepted")
	}

	duplicated := strings.Replace(encodeReceipt(t, receipt), `"phase":"red"`, `"phase":"red","phase":"red"`, 1)
	if err := Validate("red", duplicated, ""); err == nil {
		t.Fatal("duplicate JSON keys were silently accepted")
	}
}

func redFixture(t *testing.T) (map[string]any, map[string]any) {
	t.Helper()
	acceptance := writeArtifact(t, "approved-case.sysml", "approved acceptance criteria")
	testSource := writeArtifact(t, "red-test.go", "func TestApprovedAcceptance(t *testing.T) { t.Fatal(\"gap\") }")
	artifacts := map[string]any{"acceptance": acceptance, "test_source": testSource}
	receipt := commonReceipt("red", "task")
	receipt["red"] = map[string]any{
		"acceptance_id": "VC-UC05-01", "acceptance": acceptance,
		"test_id": "TestApprovedAcceptance", "test_command": "go test ./src/broker -run TestApprovedAcceptance",
		"test_source": testSource, "result": "fail", "failure_class": "expected",
		"failure_reason": "the approved behavior is absent", "run": writeArtifact(t, "red.log", "expected assertion failure"),
	}
	return receipt, artifacts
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

func commonReceipt(phase, kind string) map[string]any {
	return map[string]any{
		"schema_version": 1, "phase": phase,
		"scope":  map[string]any{"kind": kind, "id": "ArtifactGeneration.UC05"},
		"source": map[string]any{"revision": strings.Repeat("a", 40), "tree_sha256": strings.Repeat("a", 64)},
		"model":  map[string]any{"revision": strings.Repeat("c", 40), "sha256": strings.Repeat("c", 64), "approved": true},
	}
}

func changeSource(receipt map[string]any) {
	receipt["source"] = map[string]any{"revision": strings.Repeat("b", 40), "tree_sha256": strings.Repeat("b", 64)}
}

func writeArtifact(t *testing.T, name, contents string) map[string]any {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write artifact fixture: %v", err)
	}
	digest := sha256.Sum256([]byte(contents))
	return map[string]any{"path": path, "sha256": hex.EncodeToString(digest[:])}
}

func encodeReceipt(t *testing.T, receipt map[string]any) string {
	t.Helper()
	contents, err := json.Marshal(receipt)
	if err != nil {
		t.Fatalf("encode receipt: %v", err)
	}
	return string(contents)
}

func cloneReceipt(t *testing.T, receipt map[string]any) map[string]any {
	t.Helper()
	encoded := encodeReceipt(t, receipt)
	var clone map[string]any
	if err := json.Unmarshal([]byte(encoded), &clone); err != nil {
		t.Fatalf("clone receipt: %v", err)
	}
	return clone
}
