package gates

import (
	"strings"
	"testing"
)

func TestValidateRejectsPhaseScopeMismatchAndUnknownFields(t *testing.T) {
	receipt, _ := redFixture(t)
	encoded := encodeReceipt(t, receipt)
	if err := Validate("green", encoded, encoded); err == nil {
		t.Fatal("wrong requested phase was accepted")
	}
	if err := Validate("green", encoded, ""); err == nil {
		t.Fatal("Green accepted a missing paired receipt")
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
