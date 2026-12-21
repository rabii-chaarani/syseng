package projectRecords

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDesignFlow(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	s, a, w, o := draftFixture(t)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "model"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "model/main.sysml"), []byte("package Base;"), 0600); err != nil {
		t.Fatal(err)
	}
	sysml, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatal(err)
	}
	req := make(chan bc.ModelEvidenceCall)
	res := make(chan bc.ModelEvidenceResult)
	worker := adapter.Adapter{SysML: sysml, Scope: o.Commit.Source.Base.Scope, SnapshotRoot: root}
	go worker.Run(t.Context(), bc.ModelEvidencePort{Request: req, Result: res})
	peer := bc.ModelEvidencePortPeer{Request: req, Result: res}
	design := dc.GovernedDesign{Records: w, Validation: peer, Inspect: func(_ context.Context, q bc.ModelEvidenceCall) bc.ModelEvidenceResult {
		if q.DraftReadSet == nil || q.DraftReadSet.FirstNeedsLineage == nil || q.DraftPredecessor != nil || q.Draft[0] != o.Commit.Source.Overlay[0] {
			t.Fatal("unbound inspection")
		}
		return worker.InspectDraftEdit(t.Context(), q, func(_ context.Context, c bc.UC01DraftCandidate, elements []adapter.DraftElement) (adapter.DraftInventory, error) {
			inv := adapter.DraftInventory{Candidate: c, ReadInputs: []api.UC01RevisionBinding{}, Elements: map[string]adapter.DraftElementInventory{}}
			for _, e := range elements {
				name := e.QualifiedName
				if name == "" {
					name = e.ID
				}
				inv.Elements[e.ID] = adapter.DraftElementInventory{Fingerprint: e.Fingerprint, ModelElements: []string{name}, ModelingPatterns: []string{e.Kind}, Slices: o.Draft.Slices}
			}
			return inv, nil
		})
	}}
	problem, contextText := "Prevent leaks", "pump"
	call := api.DesignCall{ProblemInput: &api.DesignInput{Text: &problem, SupportingMaterialReferences: []string{}}, NeedsInput: &api.UC01NeedsInformation{ProblemContext: &contextText, AffectedStakeholders: []string{"operators"}, DesiredOutcomes: []string{"containment"}, Rationale: []string{"safety"}}, Draft: &owner.DraftProposal{StageName: "Needs", BaseRevision: "snapshot", Files: o.Commit.Source.Overlay}}
	if _, _, err := design.Submit(t.Context(), a, call, designCheck); err == nil {
		t.Fatal("disabled submission")
	}
	design.Enabled = true
	stage, review, err := design.Submit(t.Context(), a, call, designCheck)
	if err != nil || stage.Offered == nil || review == nil {
		t.Fatalf("submission %+v %v", stage, err)
	}
	caller := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "engineer", ProjectId: "proj"}
	handler := dc.NewCheckedReviewHandler(review)
	got, err := handler(t.Context(), caller, api.ReadReviewOffer{StageName: "Needs"})
	if err != nil || got.Offer == nil || got.Offer.Draft.NeedsBasis == nil || *got.Offer.Draft.NeedsBasis.Statement.Text != problem {
		t.Fatalf("missing interview: %+v %v", got, err)
	}
	result, err := handler(t.Context(), caller, api.DecideReviewOffer{OfferId: got.Offer.OfferId, DraftId: got.Offer.Draft.DraftId, Choice: "approve"})
	if err != nil || result.Outcome != api.UC01OutcomeAccepted {
		t.Fatalf("approval: %+v %v", result, err)
	}
	schedule, err := readRecord[firstSchedule](t.Context(), s.db, "proj", "", "", "uc01-draft-stage-schedule", "current")
	if err != nil || schedule.Schedule.PendingStages[0] != "Use cases" {
		t.Fatal("wrong head")
	}
	if _, _, err := design.Submit(t.Context(), a, call, designCheck); err == nil {
		t.Fatal("edited approved head")
	}
}
