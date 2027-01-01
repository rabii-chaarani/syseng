package projectRecords_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestStandalonePolicyReassessment(t *testing.T) {
	store, a, _, _ := openStandaloneFixture(t, filepath.Join(t.TempDir(), "records.sqlite"))
	who := api.AuthenticatedCaller{ProjectId: a.Caller.ProjectId, PrincipalId: "local-engineer", Role: api.CallerRoleEngineer}
	selectPoints := func(points ...string) string {
		t.Helper()
		settings, err := store.ReadWorkspaceSelection(t.Context(), who)
		if err != nil {
			t.Fatal(err)
		}
		next, err := store.SaveWorkspaceSelection(t.Context(), who, api.ReplaceApprovalPoints{ExpectedRevision: settings.PolicyRevision, Selection: api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: append([]string{}, points...)}})
		if err != nil {
			t.Fatal(err)
		}
		return next.PolicyRevision
	}
	first := selectPoints()
	s := dc.Standalone{Project: a.Caller.ProjectId}
	s.Read = func(_ context.Context, id string) (rows []records.StandaloneRevision, err error) {
		withStandaloneFence(t, store, a, func(c context.Context) error { rows, err = store.LoadStandalone(c, a, id); return err })
		return
	}
	s.Selection = func(_ context.Context, id string) (settings api.ApprovalSettings, err error) {
		withStandaloneFence(t, store, a, func(c context.Context) error { settings, err = store.StandaloneSelection(c, a, id); return err })
		return
	}
	s.Save = func(_ context.Context, id string, n api.UC01CapturedNeeds, prev string, r records.StandaloneRevision) error {
		withStandaloneFence(t, store, a, func(c context.Context) error { return store.SaveStandalone(c, a, id, n, prev, r) })
		return nil
	}
	s.Validate = func(context.Context, []bc.SourceFile) ([]string, error) { return nil, nil }
	s.Review = func(context.Context, string, string, string, string, []bc.SourceFile) (string, error) { return "", nil }
	var request api.DesignCall
	if err := json.Unmarshal([]byte(`{"problemInput":{"text":"trace"},"needsInput":{"problemContext":"testing","affectedStakeholders":["dev"],"desiredOutcomes":["evidence"],"rationale":["trust"]},"draft":{"stageName":"Needs","baseRevision":"new","files":[{"path":"Needs.sysml","contents":"package Needs {}"}]}}`), &request); err != nil {
		t.Fatal(err)
	}
	submit := func(point string, want string) *api.StandaloneDesignStatus {
		t.Helper()
		request.Draft.StageName = point
		request.Draft.Files[0].Path = point + ".sysml"
		r, err := s.Submit(t.Context(), request)
		if err != nil || r.Standalone == nil || r.Standalone.Status != want {
			t.Fatalf("%s: %+v %v", point, r, err)
		}
		request.Draft.BaseRevision = r.Standalone.Revision
		return r.Standalone
	}
	needs := submit("Needs", "approved")
	submit("Use cases", "approved")
	submit("Requirements", "approved")
	selectPoints("Use cases")
	rows, err := s.Read(t.Context(), needs.DesignId)
	if err != nil || len(rows) != 1 || rows[0].PolicyRevision != first || rows[0].ID != needs.Revision {
		t.Fatal("lost prefix or retained obsolete acceptance", rows, err)
	}
	if r, err := s.Submit(t.Context(), request); err != nil || r.Outcome != api.UC01OutcomeRejected {
		t.Fatal("replayed obsolete draft", r, err)
	}
	request.Draft.BaseRevision = needs.Revision
	pending := submit("Use cases", "pending")
	selectPoints()
	request.Draft.BaseRevision = "review:" + pending.Revision
	if r, err := s.Submit(t.Context(), request); err != nil || r.Outcome != api.UC01OutcomeRejected {
		t.Fatal("replayed retired offer", r, err)
	}
	request.Draft.BaseRevision = needs.Revision
	submit("Use cases", "approved")

	reader := dc.WorkspaceReader{Author: a.Caller, DesignID: needs.DesignId, Profile: a.ProfileId, Records: store,
		Enrolled: func(context.Context, api.AuthenticatedCaller) bool { return true },
		Resolve:  func(context.Context, []bc.SourceFile) ([]json.RawMessage, error) { return nil, nil }}
	view, err := reader.Read(t.Context(), who, api.ReadWorkspace{DesignId: needs.DesignId})
	if err != nil || len(view.History) != 2 || view.History[0].Origin != api.DecisionRouteAutomatic || view.History[0].PolicyRevision != first || view.History[1].Revision.RevisionKey == pending.Revision {
		t.Fatal("wrong active decisions", view, err)
	}

	changed := reader
	changed.Resolve = func(context.Context, []bc.SourceFile) ([]json.RawMessage, error) {
		selectPoints("Implementation")
		return []json.RawMessage{json.RawMessage(`{}`)}, nil
	}
	if view, err := changed.Read(t.Context(), who, api.ReadWorkspace{DesignId: needs.DesignId}); err == nil || view.ModelApiJson != nil || len(view.History) != 0 {
		t.Fatal("returned decisions across policy revisions")
	}
	selectPoints("Requirements")
	s.Review = func(context.Context, string, string, string, string, []bc.SourceFile) (string, error) {
		selectPoints()
		return "approved", nil
	}
	request.Draft.StageName = "Requirements"
	request.Draft.Files[0].Path = "Requirements.sysml"
	if r, err := s.Submit(t.Context(), request); err == nil || r.Outcome == api.UC01OutcomeAccepted {
		t.Fatal("committed a stale human decision", r, err)
	}
	rows, err = s.Read(t.Context(), needs.DesignId)
	if err != nil || len(rows) != 2 {
		t.Fatal("lost accepted prefix after offer retirement", rows, err)
	}
}
