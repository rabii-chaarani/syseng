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
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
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
	worker := adapter.Adapter{SysML: sysml, Scope: o.Commit.Source.Base.Scope, SnapshotRoot: root}
	var earlier []api.UC01RevisionBinding
	observedPump := false
	design := dc.GovernedDesign{Records: w, Open: worker.DraftSession(func(_ context.Context, c bc.UC01DraftCandidate, elements []adapter.DraftElement) (adapter.DraftInventory, error) {
		inv := adapter.DraftInventory{Candidate: c, ReadInputs: append([]api.UC01RevisionBinding{}, earlier...), Elements: map[string]adapter.DraftElementInventory{}}
		for _, e := range elements {
			if c.StageName == "Use cases" && c.Fingerprint != "" && e.QualifiedName == "Pump" {
				observedPump = true
			}
			name := e.QualifiedName
			if name == "" {
				name = e.ID
			}
			inv.Elements[e.ID] = adapter.DraftElementInventory{Fingerprint: e.Fingerprint, ModelElements: []string{name}, ModelingPatterns: []string{e.Kind}, Slices: o.Draft.Slices}
		}
		return inv, nil
	})}
	o.Commit.Source.Overlay[0].Contents = "package Pump { part def Motor; }"
	problem, contextText := "Prevent leaks", "pump"
	call := api.DesignCall{ProblemInput: &api.DesignInput{Text: &problem, SupportingMaterialReferences: []string{}}, NeedsInput: &api.UC01NeedsInformation{ProblemContext: &contextText, AffectedStakeholders: []string{"operators"}, DesiredOutcomes: []string{"containment"}, Rationale: []string{"safety"}}, Draft: &owner.DraftProposal{StageName: "Needs", BaseRevision: "snapshot", Files: o.Commit.Source.Overlay}}
	if _, _, err := design.Submit(t.Context(), a, call, designCheck); err == nil {
		t.Fatal("disabled submission")
	}
	design.Enabled = true
	a.ProfileId = "claude-code"
	a.ActualRoute = a.Operation
	_, fp, err := gateway.BindDesignDraft(call)
	if err != nil {
		t.Fatal(err)
	}
	a.RequestFingerprint = &fp
	observed := make(chan api.AgentAttempt, 1)
	observed <- a
	reports := make(chan api.AttemptReport, 1)
	host := api.HostObservationPort{Observed: observed, Report: reports}
	results := make(chan *bc.ProjectRecordsResult, 1)
	results <- &bc.ProjectRecordsResult{Policy: &bc.StoredAttemptPolicy{ProjectId: "proj", AttemptId: a.AttemptId, Operation: a.Operation, PolicyRevision: "p1", Workflow: "NativeDesign", Step: "Design", RequiredTool: a.Operation, RequiredStep: "Design", StepPermits: true}}
	g := gateway.OperationGateway{Records: bc.ProjectRecordsPortPeer{Selection: make(chan *bc.RecordSelection, 1), Records: results}, BindAgentCall: gateway.BindDesignDraft, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
	stage, review, err := g.SubmitDesign(t.Context(), host, api.AgentDispatch{Attempt: a, Request: call}, design)
	if len(reports) != 1 {
		t.Fatalf("missing report: %v", err)
	}
	report := <-reports
	if len(report.EffectOutcomes) != 1 || report.EffectOutcomes[0] != "effect produced" {
		t.Fatalf("unsuccessful submission: %+v %v", report, err)
	}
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

	earlier = []api.UC01RevisionBinding{got.Offer.Draft.Revision}
	next := api.DesignCall{Draft: &owner.DraftProposal{StageName: "Use cases", BaseRevision: "snapshot", Files: []bc.SourceFile{{Path: "model/use.sysml", Contents: "package PumpUseCases { part motor : Pump::Motor; }"}}}}
	a.AttemptId = "two"
	checked, tx, err := design.Submit(t.Context(), a, next, designCheck)
	if err != nil || tx == nil || checked.Offered == nil || !observedPump || len(checked.Offered.Draft.Inputs) != 1 || checked.Offered.Draft.Inputs[0] != earlier[0] {
		t.Fatalf("approved source absent during later review: %+v %v %v", checked.CheckEvidence, observedPump, err)
	}
	next.Draft.Files[0].Path = "model/main.sysml"
	if _, _, err := design.Submit(t.Context(), a, next, designCheck); err == nil {
		t.Fatal("shadowed approved source")
	}
}
