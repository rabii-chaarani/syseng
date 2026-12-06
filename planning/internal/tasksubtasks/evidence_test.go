package tasksubtasks

import "testing"

// The integrated evidence task reconciles existing native records. Its case
// inventory describes report coverage and does not add new executions.
func TestIntegratedEvidenceKeepsOneReview(t *testing.T) {
	scope := Source{ID: "Syseng.integrated-evidence", Phase: "verification",
		Outcome: "Link observed cases and both exact native build identities to the pinned model.", VerificationCases: []string{"VC-01", "VC-02"}}
	steps := generateExample(t, scope)[scope.ID]
	if len(steps) != 2 || steps[0].VerificationCase != "" || steps[1].Acceptance != scope.Outcome {
		t.Fatalf("integration scope was lost: %+v", steps)
	}
}
