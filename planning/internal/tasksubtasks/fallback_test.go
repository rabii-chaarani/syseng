package tasksubtasks

import (
	"strings"
	"testing"
)

// An atomic wire still has an approved boundary that can guide its fixture
// and its observation. The generic Red execution instruction omits it.
func TestSingleCriterionRedKeepsExpectedBehavior(t *testing.T) {
	const expected = "Exercise the modeled typed connection through both endpoints."
	scope := Source{ID: "LocalBroker.wire.humanDecisions.red", Phase: "red", ExpectedBehavior: expected,
		Outcome: "Write and run focused tests."}
	steps := generateExample(t, scope)[scope.ID]
	if len(steps) != 2 || steps[0].Acceptance != expected || !strings.Contains(steps[1].Acceptance, expected) {
		t.Fatalf("wire scope was lost: %+v", steps)
	}
}
