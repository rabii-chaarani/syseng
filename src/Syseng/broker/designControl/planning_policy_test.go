package designcontrol

import (
	"slices"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestPlanningRejectsStaleWorkspaceEvidence(t *testing.T) {
	f := workspaceFinalFixture(t, []string{})
	completePlanningDesign(t, &f)
	if _, err := f.ValidatedDesign(); err != nil {
		t.Fatal(err)
	}
	f.Settings.PolicyRevision = "p2"
	for _, point := range []string{"Needs", "Scenario agreement", "Final validation"} {
		f.Settings.Selection.Points = []string{point}
		if _, err := f.ValidatedDesign(); err == nil {
			t.Errorf("accepted reopened %s", point)
		}
	}
	f.Settings.Selection.Points = []string{"Implementation"}
	if _, err := f.ValidatedDesign(); err != nil {
		t.Fatal("unchanged design decisions should survive delivery-only edits", err)
	}
	checkPlanningTerms(t, &f)
}

func checkPlanningTerms(t *testing.T, f *StandaloneFinal) {
	f.Current.Terms = slices.Clone(f.Current.Terms)
	f.Current.Terms[0].Inputs = "stale"
	if _, err := f.ValidatedDesign(); err == nil {
		t.Error("changed scenario terms")
	}
	f.Current.Terms[0].Inputs = "test"
	f.Settings = api.ApprovalSettings{}
	if _, err := f.ValidatedDesign(); err == nil {
		t.Error("missing project policy")
	}
}
