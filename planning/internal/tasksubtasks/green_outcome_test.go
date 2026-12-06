package tasksubtasks

import "testing"

// Some imported Greens kept earlier expected-behavior text alongside a more
// complete accepted outcome. The latter defines the implementation scope.
func TestGreenScopeUsesAcceptedOutcome(t *testing.T) {
	scope := Source{ID: "GoVerification.uc08NativeLifecycle", Phase: "green",
		ExpectedBehavior: "The approved cases pass.", Outcome: "Record approved native results and independent review."}
	if got := generateExample(t, scope)[scope.ID][0].Acceptance; got != scope.Outcome {
		t.Fatalf("got %q, want the accepted Green outcome %q", got, scope.Outcome)
	}
}
