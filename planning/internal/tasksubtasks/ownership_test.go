package tasksubtasks

import "testing"

// A Green can cite more cases than its paired Red owns. The generated checks
// still represent only the case that has a matching baseline observation.
// The typed fixture carries the case path alongside a legacy reference.
func TestScopeUsesRedOwnership(t *testing.T) {
	red := Source{ID: "broker.red", Phase: "red", ImplementationTask: "broker", Outcome: "generic Red",
		ExpectedBehavior: "Approve the checked request", VerificationCases: []string{"VC-01"},
		VerificationTests: []byte(`[{"id":"VC-01","path":"checks/approve.go"},"legacy"]`)}
	green := Source{ID: "broker", Phase: "green", Outcome: red.ExpectedBehavior, VerificationCases: []string{"VC-01", "VC-02"}}
	groups := generateExample(t, red, green)
	if len(groups[green.ID]) != 2 {
		t.Fatalf("Green group contains unrelated case work: %+v", groups[green.ID])
	}
	before, after := groups[red.ID][1], groups[green.ID][1]
	if before.FixturePath != "checks/approve.go" || after.FixturePath != before.FixturePath || before.PairedTask != after.ID || after.PairedTask != before.ID {
		t.Fatalf("case provenance or pairing was lost: before=%+v after=%+v", before, after)
	}
}
