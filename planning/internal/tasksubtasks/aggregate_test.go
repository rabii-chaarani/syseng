package tasksubtasks

import "testing"

// An endpoint aggregate checks the existing child results and original Red
// across the component. It does not claim an additional case implementation.
func TestAggregateUsesExistingEndpointEvidence(t *testing.T) {
	scope := Source{ID: "LocalBroker.implement", Phase: "green", Label: "Aggregate: Implement LocalBroker endpoints",
		Outcome: "Repeat the original Red and combine the results of its endpoint Greens.", VerificationCases: []string{"VC-01"}}
	steps := generateExample(t, scope)[scope.ID]
	if len(steps) != 2 || steps[0].Label != "Confirm the endpoint Greens" || steps[1].Acceptance != scope.Outcome {
		t.Fatalf("aggregate scope changed: %+v", steps)
	}
}
