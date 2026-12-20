package gates

import (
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
