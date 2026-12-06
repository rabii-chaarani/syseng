// A criterion provides the same observation to both implementation phases.
// Verification reports can reuse accepted observations at the parent scope.
package tasksubtasks

type criterion struct {
	key, label, acceptance string
	caseID, fixture        string
}

type criterionAction struct{ label, evidence string }

var criterionActions = map[string]criterionAction{
	"red":          {"Reproduce ", "Record the expected failure against the pinned baseline. "},
	"green":        {"Implement and check ", "Verify the candidate within the parent's approved test scope. "},
	"verification": {"Verify ", "Record the observed result and its evidence for this parent scope. "},
}

func (s Source) criterionStep(c criterion) Step {
	action, exists := criterionActions[s.Phase]
	if !exists {
		action = criterionActions["verification"]
	}
	return Step{ID: s.stepID(c.key), Label: action.label + c.label,
		Acceptance: action.evidence + c.acceptance, VerificationCase: c.caseID, FixturePath: c.fixture}
}
