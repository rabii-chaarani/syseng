package designcontrol

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type workspaceHistory struct{ snapshot *st.DesignSnapshot }

func (h workspaceHistory) ReadWorkspaceDesign(context.Context, api.AuthenticatedCaller, api.AuthenticatedCaller, string, string) (st.DesignSnapshot, error) {
	return *h.snapshot, nil
}

func finalReader(f StandaloneFinal, snapshot *st.DesignSnapshot) WorkspaceReader {
	return WorkspaceReader{
		Author:   api.AuthenticatedCaller{Role: api.CallerRoleAgent, ProjectId: f.Reviewer.ProjectId, PrincipalId: "agent"},
		DesignID: f.Qualification.Design, Profile: "installed-codex", Records: workspaceHistory{snapshot},
		Enrolled: func(context.Context, api.AuthenticatedCaller) bool { return true },
		Resolve: func(context.Context, []bc.SourceFile) ([]json.RawMessage, error) {
			return []json.RawMessage{json.RawMessage(`{}`)}, nil
		},
	}
}

func TestWorkspaceFinalRequiresQualification(t *testing.T) {
	f := workspaceFinalFixture(t, []string{})
	reader := finalReader(f, &st.DesignSnapshot{History: f.History, Settings: f.Settings})
	got, err := reader.Read(t.Context(), f.Reviewer, api.ReadWorkspace{DesignId: f.Qualification.Design})
	if err != nil || got.Outcome != api.UC01OutcomeBlocked || len(got.Findings) == 0 || *got.StageName != "Final validation" {
		t.Fatalf("missing qualification not reported: %v %v %v", *got.StageName, got.Outcome, err)
	}
}

func TestWorkspaceFinalDecisions(t *testing.T) {
	for _, points := range [][]string{{}, {"Scenario agreement"}, {"Final validation"}, {"Scenario agreement", "Final validation"}} {
		f := workspaceFinalFixture(t, points)
		completePlanningDesign(t, &f)
		snapshot := st.DesignSnapshot{History: f.History, Current: f.Current, Settings: f.Settings}
		qualification, err := json.Marshal(f.Qualification)
		if err != nil {
			t.Fatal(err)
		}
		reader := finalReader(f, &snapshot)
		reader.Qualification = qualification
		request := api.ReadWorkspace{DesignId: f.Qualification.Design}
		status, err := reader.Read(t.Context(), f.Reviewer, request)
		if err != nil || status.Outcome != api.UC01OutcomeComplete || len(status.History) != 13 || *status.StageName != "Final validation" {
			t.Fatalf("missing final status %v %v %v", status.Outcome, status.Findings, err)
		}
		for i, point := range []string{"Scenario agreement", "Final validation"} {
			d := status.History[11+i]
			if d.Revision.StageName != point || d.Revision.Fingerprint != f.Qualification.Fingerprint || d.Revision.RevisionKey != f.Qualification.Revision || d.PolicyRevision != f.Settings.PolicyRevision || d.Origin != []api.DecisionRoute{f.Current.ScenarioOrigin, f.Current.FinalOrigin}[i] || d.Outcome != []api.UC01Outcome{api.UC01OutcomeAccepted, api.UC01OutcomeComplete}[i] {
				t.Fatalf("wrong history entry %v", d)
			}
		}
		wire, err := json.Marshal(status)
		if err != nil || bytes.Contains(wire, []byte(f.Current.Attempt)) || bytes.Contains(wire, []byte(f.Current.Key)) || bytes.Contains(wire, []byte("Scenario/declared")) {
			t.Fatal("protected checkpoint or offer escaped the status projection")
		}
		changed := f.Qualification
		changed.ExpectedTrace = "different report"
		reader.Qualification, _ = json.Marshal(changed)
		invalid, err := reader.Read(t.Context(), f.Reviewer, request)
		if err != nil || invalid.Outcome != api.UC01OutcomeBlocked || len(invalid.History) != 11 {
			t.Fatal("retained decisions for changed qualification")
		}
		reader.Qualification = qualification
		snapshot.Current.Outcomes = nil
		got, err := reader.Read(t.Context(), f.Reviewer, request)
		if err != nil || got.Outcome != api.UC01OutcomeBlocked || len(got.Findings) == 0 || len(got.History) > 12 {
			t.Fatal("lost observations did not block completion")
		}
	}
}

func TestWorkspaceFinalChangesDuringResolution(t *testing.T) {
	for _, change := range []string{"policy", "checkpoint"} {
		f := workspaceFinalFixture(t, []string{})
		completePlanningDesign(t, &f)
		snapshot := st.DesignSnapshot{History: f.History, Current: f.Current, Settings: f.Settings}
		reader := finalReader(f, &snapshot)
		reader.Qualification, _ = json.Marshal(f.Qualification)
		reader.Resolve = func(context.Context, []bc.SourceFile) ([]json.RawMessage, error) {
			if change == "policy" {
				snapshot.Settings.PolicyRevision = "changed"
			} else {
				snapshot.Current = st.Checkpoint{}
			}
			return []json.RawMessage{json.RawMessage(`{}`)}, nil
		}
		got, err := reader.Read(t.Context(), f.Reviewer, api.ReadWorkspace{DesignId: f.Qualification.Design})
		if err == nil || got.Outcome != "" || got.ModelApiJson != nil {
			t.Fatalf("stale snapshot after %s change", change)
		}
	}
}

func TestWorkspaceFinalRejection(t *testing.T) {
	for _, stage := range []string{"Standalone scenario agreement", "Final validation"} {
		f := workspaceFinalFixture(t, []string{"Scenario agreement", "Final validation"})
		f.Prompt = func(_ context.Context, _, point, _, _ string, _ []bc.SourceFile) (string, error) {
			if point == stage {
				return "withheld", nil
			}
			return "approved", nil
		}
		f.Check = func(context.Context, []bc.SourceFile, bool) ([]map[string]string, error) {
			return []map[string]string{{"result": "correct"}}, nil
		}
		if _, err := f.Review(t.Context()); err != nil {
			t.Fatal(err)
		}
		reader := finalReader(f, &st.DesignSnapshot{History: f.History, Current: f.Current, Settings: f.Settings})
		reader.Qualification, _ = json.Marshal(f.Qualification)
		status, err := reader.Read(t.Context(), f.Reviewer, api.ReadWorkspace{DesignId: f.Qualification.Design})
		count := 12
		if stage == "Final validation" {
			count = 13
		}
		if err != nil || status.Outcome != api.UC01OutcomeRejected || len(status.History) != count || status.History[count-1].Outcome != api.UC01OutcomeRejected || status.History[count-1].Origin != api.DecisionRouteHumanReview {
			t.Fatalf("missing rejection at %s: %v %v %v", stage, status.Outcome, status.Findings, err)
		}
	}
}
