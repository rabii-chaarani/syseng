package designcontrol

import (
	"context"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
)

func TestPlanningValidation(t *testing.T) {
	f := finalSessionFixture(t)
	if _, err := f.ValidatedDesign(); err == nil {
		t.Fatal("unvalidated design")
	}
	completePlanningDesign(t, &f)
	design, err := f.ValidatedDesign()
	if err != nil || design.Start.ModelRevision != f.Qualification.Revision || !slices.Equal(design.Start.ScenarioSelections, []string{"Scenario"}) {
		t.Fatalf("validated scope: %+v %v", design, err)
	}
	f.Current.Outcomes[0]["result"] = "wrong"
	if _, err := f.ValidatedDesign(); err == nil {
		t.Fatal("accepted failed observations")
	}
	f.Current.Outcomes[0]["result"] = "correct"
	f.History[0].Files[0].Contents = "changed"
	if _, err := f.ValidatedDesign(); err == nil {
		t.Fatal("accepted changed assembly")
	}
}

func completePlanningDesign(t *testing.T, f *StandaloneFinal) {
	f.Check = func(context.Context, []bc.SourceFile, bool) ([]map[string]string, error) {
		return []map[string]string{{"result": "correct"}}, nil
	}
	f.Save = func(st.Checkpoint, st.Checkpoint) error { return nil }
	f.Prompt = func(_ context.Context, _, stage, _, _ string, _ []bc.SourceFile) (string, error) {
		if stage == "Final validation" {
			return "confirmed", nil
		}
		return "approved", nil
	}
	if phase, err := f.Review(t.Context()); err != nil {
		t.Fatalf("final: %s %v", phase, err)
	}
}
