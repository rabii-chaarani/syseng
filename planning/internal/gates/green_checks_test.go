package gates

import "testing"

func TestValidateGreenRequiresPassingCheckAndIndependentReview(t *testing.T) {
	red, artifacts := redFixture(t)
	green := greenFixture(t, artifacts)
	bad := cloneReceipt(t, green)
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
