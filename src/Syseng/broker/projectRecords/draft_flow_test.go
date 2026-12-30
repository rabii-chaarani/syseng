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
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDesignFlow(t *testing.T) {
	for _, variant := range []string{"edited", "unchanged", "removed", "clarify", "upstream", "upstream scenario", "open scenario", "withheld scenario", "registration failure", "provider ack loss", "provider stale read", "provider forged rules", "provider invalid validation", "provider rollback", "provider suppressed", "provider wrong key", "provider missing version"} {
		t.Run(variant, func(t *testing.T) { designFlow(t, variant) })
	}
}

func designFlow(t *testing.T, variant string) {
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
			inv.Elements[e.ID] = adapter.DraftElementInventory{Fingerprint: e.Fingerprint, ModelElements: []string{name}, ModelingPatterns: []string{e.Kind}, Slices: slicesForStage(c.StageName)}
		}
		return inv, nil
	})}
	o.Commit.Source.Overlay[0].Contents = "package Pump { part def Motor; }"
	if variant == "provider invalid validation" {
		o.Commit.Source.Overlay[0].Contents = "package Pump { part def Motor; part def Motor; }"
	}
	if variant == "removed" {
		o.Commit.Source.Overlay[0].Contents = "package Pump { part def Motor; part def Operator; }"
	}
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
	if variant == "provider rollback" || variant == "provider suppressed" {
		design.Admission = &designwork.DraftAdmission{Invocation: "original", Forward: func(effect bc.StagedEffect, _ bc.ProjectRecordUpdate) (*bc.UC01DraftWriteKey, error) {
			if variant == "provider suppressed" {
				if err := saveRecord(t.Context(), s.db, "proj", "", "", "design-version", "current", "changed"); err != nil {
					t.Fatal(err)
				}
			} else if _, err := s.db.Exec(`CREATE TRIGGER reject_draft BEFORE INSERT ON project_records WHEN NEW.record_type='uc01-draft-source' BEGIN SELECT RAISE(ABORT,'refused'); END`); err != nil {
				t.Fatal(err)
			}
			return &bc.UC01DraftWriteKey{Exchange: bc.EvidenceExchange{InvocationId: "original", RequestId: "record-write"}, EffectId: effect.EffectId}, nil
		}}
		stage, review, write, err := design.SubmitWithDisposition(t.Context(), a, call, designCheck)
		want, outcome := bc.UC01DraftWriteDispositionFailed, api.UC01OutcomeFailed
		if variant == "provider suppressed" {
			want, outcome = bc.UC01DraftWriteDispositionNoAttempt, api.UC01OutcomeBlocked
		}
		var count int
		if dbErr := s.db.QueryRow("SELECT COUNT(*) FROM project_records WHERE record_type IN ('uc01-validation-registration','uc01-draft-pending','uc01-draft-source')").Scan(&count); dbErr != nil || count != 0 || err == nil || write != want || stage.Outcome != outcome || review != nil {
			t.Fatalf("write=%s outcome=%s count=%d err=%v", write, stage.Outcome, count, err)
		}
		return
	}
	if variant == "registration failure" {
		if _, err := s.db.Exec(`CREATE TRIGGER fail_registration BEFORE INSERT ON project_records
			WHEN NEW.record_type='uc01-validation-registration' BEGIN SELECT RAISE(ABORT, 'registration failed'); END`); err != nil {
			t.Fatal(err)
		}
	}
	lost := &lostRegistrationAck{DraftWriter: w, t: t, variant: variant}
	badReceipt := variant == "provider wrong key" || variant == "provider missing version"
	if badReceipt || variant == "provider ack loss" || variant == "provider stale read" || variant == "provider forged rules" || variant == "provider invalid validation" {
		t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "1")
		design.Records = lost
	}
	stage, review, err := g.SubmitDesign(t.Context(), host, api.AgentDispatch{Attempt: a, Request: call}, design)
	if len(reports) != 1 {
		t.Fatalf("missing report: %v", err)
	}
	report := <-reports
	if badReceipt || variant == "provider forged rules" {
		if err == nil || len(report.EffectOutcomes) != 0 || lost.writes != 0 || lost.settlements != 0 || review != nil {
			t.Fatalf("uncorrelated evidence reached settlement or claimed effect: %+v", report)
		}
		return
	}
	if len(report.EffectOutcomes) != 1 || report.EffectOutcomes[0] != "effect produced" {
		t.Fatalf("unsuccessful submission: %+v %v", report, err)
	}
	if variant == "registration failure" {
		var count int
		if queryErr := s.db.QueryRow("SELECT COUNT(*) FROM project_records WHERE record_type IN ('uc01-validation-registration', 'uc01-draft-pending')").Scan(&count); queryErr != nil {
			t.Fatal(queryErr)
		}
		src, readErr := readRecord[bc.UC01WorkingDraftSource](t.Context(), s.db, "proj", "", "", draftSource, "Needs")
		if err == nil || review != nil || stage.Offered != nil || count != 0 || readErr != nil || src == nil || src.Overlay[0].Contents != o.Commit.Source.Overlay[0].Contents {
			t.Fatalf("registration failure lost committed source or published review: %v %v %+v", err, readErr, src)
		}
		return
	}
	if variant == "provider stale read" {
		if err == nil || lost.writes != 1 || lost.reads != 1 || review != nil || stage.Offered != nil {
			t.Fatal("stale readback continued or retried")
		}
		return
	}
	if variant == "provider invalid validation" {
		if err != nil || stage.Outcome != api.UC01OutcomeFailed || stage.CheckEvidence == nil || len(stage.CheckEvidence.Findings) == 0 || len(stage.CheckEvidence.Recipients) != 2 || stage.EditEvidence == nil || !stage.EditEvidence.Committed || len(stage.Current.Working) != 1 || stage.Current.LastValidationSequence != 1 || review != nil || stage.Offered != nil {
			t.Fatalf("missing failed validation evidence: %+v %v", stage, err)
		}
		return
	}
	if err != nil || stage.Offered == nil || review == nil {
		t.Fatalf("submission %+v %v", stage, err)
	}
	caller := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "engineer", ProjectId: "proj"}
	if variant == "provider ack loss" {
		got, err := dc.NewCheckedReviewHandler(review)(t.Context(), caller, api.ReadReviewOffer{StageName: "Needs"})
		if err != nil || lost.writes != 1 || lost.reads != 1 || got.Offer == nil || got.Offer.OfferId != lost.id || got.Offer.OfferId != stage.Offered.OfferId {
			t.Fatalf("lost acknowledgement replay or wrong offer: %+v %+v %v", lost, got, err)
		}
		return
	}
	upstreamScenario := variant == "upstream scenario"
	withheld := variant == "withheld scenario"
	if upstreamScenario || variant == "open scenario" || withheld {
		if upstreamScenario {
			variant = "upstream"
		}
		terms := bc.UC01EarlyScenarioTerms{
			Base: o.Commit.Source.Base, OverlaySnapshotId: "overlay", ClosureFingerprint: "closure",
			Request: api.SimulationRequest{ScenarioName: "Pump::Start"}, BoundInputs: "speed=2", ExpectedBehaviour: "running",
		}
		review = dc.WithScenarioOffer(review, bc.UC01CheckedScenarioOffer{
			Scope:              bc.UC01ScenarioReviewScope{Reviewer: caller, Offer: *stage.Offered},
			ValidationSequence: stage.Current.LastValidationSequence,
			Proposal:           bc.UC01EarlyScenarioProposal{Reviewer: caller, Terms: terms},
			Verified:           bc.UC01VerifiedEarlyScenario{Revision: stage.Offered.Draft.Revision, Terms: terms},
		})
	}
	handler := dc.NewCheckedReviewHandler(review)
	got, err := handler(t.Context(), caller, api.ReadReviewOffer{StageName: "Needs"})
	if err != nil || got.Offer == nil || got.Offer.Draft.NeedsBasis == nil || *got.Offer.Draft.NeedsBasis.Statement.Text != problem {
		t.Fatalf("missing interview: %+v %v", got, err)
	}
	if variant == "open scenario" || withheld {
		if got.ProposedScenario == nil {
			t.Fatal("missing checked scenario before replacement")
		}
		if withheld {
			vote := api.DecideReviewOffer{OfferId: got.Offer.OfferId, DraftId: got.Offer.Draft.DraftId, Choice: "withhold",
				ScenarioDecision: &api.UC01ProtectedScenarioDecision{Agreed: true, ReviewedTerms: *got.ProposedScenario}}
			held, voteErr := handler(t.Context(), caller, vote)
			if voteErr != nil || held.Outcome != api.UC01OutcomeQuestion || held.ScenarioOutcome != api.UC01ScenarioAgreementOutcomeRecorded {
				t.Fatalf("missing withheld agreement: %+v %v", held, voteErr)
			}
		}
		call.Draft.Files[0].Contents = "package Pump { part def Motor; part def Spare; }"
		a.AttemptId = "replace"
		changed, fresh, submitErr := design.Submit(t.Context(), a, call, designCheck)
		if submitErr != nil || fresh == nil || changed.Offered == nil || changed.Offered.OfferId == got.Offer.OfferId {
			t.Fatalf("replace undecided draft: %+v %v", changed, submitErr)
		}
		record, readErr := readRecord[bc.UC01ScenarioAgreementRecord](t.Context(), s.db, "proj", "", "", scenarioReviewKind, "Needs")
		if readErr != nil || record == nil || record.Accepted != nil || record.RetiredBy == nil ||
			record.RetiredBy.Cause != bc.UC01ScenarioRetirementCauseSuperseded ||
			!sameScenarioValue(&record.RetiredBy.Previous.Offer, got.Offer) || record.RetiredBy.Previous.Reviewer != caller {
			t.Fatalf("unsettled supersession: %+v %v", record, readErr)
		}
		target := bc.UC01EarlyTarget{AttemptId: "early", Revision: got.Offer.Draft.Revision, ScenarioId: "Pump::Start"}
		if live, _ := w.ReadScenarioAgreement(t.Context(), caller, target); live != nil {
			t.Fatal("superseded scenario remained available")
		}
		return
	}
	mixed, err := handler(t.Context(), caller, api.DecideReviewOffer{OfferId: got.Offer.OfferId, DraftId: got.Offer.Draft.DraftId, Choice: "approve", FinalConfirmation: &api.UC01FinalConfirmation{}})
	if err != nil || mixed.Outcome != api.UC01OutcomeRejected {
		t.Fatal("ordinary review accepted a final confirmation")
	}
	approvalCall := api.DecideReviewOffer{OfferId: got.Offer.OfferId, DraftId: got.Offer.Draft.DraftId, Choice: "approve"}
	if upstreamScenario {
		if got.ProposedScenario == nil {
			t.Fatal("earlier offer did not carry a checked scenario")
		}
		approvalCall.ScenarioDecision = &api.UC01ProtectedScenarioDecision{Agreed: true, ReviewedTerms: *got.ProposedScenario}
	}
	result, err := handler(t.Context(), caller, approvalCall)
	if upstreamScenario && result.ScenarioOutcome != api.UC01ScenarioAgreementOutcomeRecorded {
		t.Fatalf("earlier agreement was not retained: %+v %v", result, err)
	}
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
	if variant == "removed" {
		next.Draft.Files[0].Contents = "package PumpUseCases { part motor : Pump::Motor; part user : Pump::Operator; }"
	}
	original := next.Draft.Files[0].Contents
	a.AttemptId = "two"
	checked, tx, err := design.Submit(t.Context(), a, next, designCheck)
	if err != nil || tx == nil || checked.Offered == nil || !observedPump || len(checked.Offered.Draft.Inputs) != 1 || checked.Offered.Draft.Inputs[0] != earlier[0] {
		t.Fatalf("approved source absent during later review: %+v %v %v", checked.CheckEvidence, observedPump, err)
	}
	if variant == "clarify" || variant == "upstream" {
		h := dc.NewCheckedReviewHandler(tx)
		shown, err := h(t.Context(), caller, api.ReadReviewOffer{StageName: "Use cases"})
		if err != nil || shown.Offer == nil {
			t.Fatal("missing checked use case", err)
		}
		vote := api.DecideReviewOffer{OfferId: shown.Offer.OfferId, DraftId: shown.Offer.Draft.DraftId, Choice: "withhold", FeedbackKind: "unresolvedDecision"}
		if variant == "upstream" {
			vote.FeedbackKind = "affectsEarlierApproval"
			vote.EarlierOfferId = &got.Offer.OfferId
		}
		held, err := h(t.Context(), caller, vote)
		if err != nil || held.Outcome != api.UC01OutcomeQuestion {
			t.Fatal("withhold", held, err)
		}
		next.Draft.Files[0].Contents = "package PumpUseCases { part motor : Pump::Motor; part backup : Pump::Motor; }"
		a.AttemptId = "blocked"
		prompt, blocked, err := design.Submit(t.Context(), a, next, designCheck)
		if err != nil || blocked != nil || prompt.Offered != nil || prompt.Outcome != api.UC01OutcomeQuestion || prompt.Reason == "" || len(prompt.Current.Approved) != 0 {
			t.Errorf("missing safe next prompt: %+v %v", prompt, err)
		}
		if variant == "upstream" {
			if held.EarlierRevision == nil || *held.EarlierRevision != earlier[0] {
				t.Fatal("wrong earlier approval")
			}
			reopened, err := h(t.Context(), caller, api.ReopenApprovedStage{ApprovedRevision: *held.EarlierRevision})
			if err != nil || reopened.Outcome != api.UC01OutcomeAccepted {
				t.Fatal("explicit reopen", err)
			}
			if upstreamScenario {
				record, readErr := readRecord[bc.UC01ScenarioAgreementRecord](t.Context(), s.db, "proj", "", "", scenarioReviewKind, "Needs")
				if readErr != nil || record == nil || record.Accepted != nil || record.RetiredBy == nil ||
					record.RetiredBy.Cause != bc.UC01ScenarioRetirementCauseReopened ||
					!sameScenarioValue(&record.RetiredBy.Previous.Offer, got.Offer) || record.RetiredBy.Previous.Reviewer != caller {
					t.Fatalf("earlier scenario did not retire against its own offer: %+v %v", record, readErr)
				}
			}
			earlier = nil
			call.Draft.Files[0].Contents = "package Pump { part def Motor; part def Spare; }"
			next = call
		} else {
			vote.FeedbackKind = "clearCorrection"
			if retry, err := h(t.Context(), caller, vote); err != nil || retry.Outcome != api.UC01OutcomeRetry {
				t.Fatal("clarify", retry, err)
			}
		}
		a.AttemptId = "corrected"
		changed, fresh, err := design.Submit(t.Context(), a, next, designCheck)
		if err != nil || fresh == nil || changed.Offered == nil || changed.Offered.OfferId == vote.OfferId || changed.Offered.Draft.Revision.StageName != next.Draft.StageName || len(changed.Current.Approved) != len(earlier) {
			t.Fatalf("no fresh corrected offer: %+v %v", changed, err)
		}
		return
	}
	next.Draft.Files[0].Path = "model/main.sysml"
	if _, _, err := design.Submit(t.Context(), a, next, designCheck); err == nil {
		t.Fatal("shadowed approved source")
	}
	last := review
	approve := func(transaction dc.ReviewTransaction, stageName string) {
		t.Helper()
		last = transaction
		h := dc.NewCheckedReviewHandler(transaction)
		offer, err := h(t.Context(), caller, api.ReadReviewOffer{StageName: stageName})
		if err != nil || offer.Offer == nil {
			t.Fatal("missing stage offer", stageName, err)
		}
		draft := offer.Offer.Draft
		got, err := h(t.Context(), caller, api.DecideReviewOffer{OfferId: offer.Offer.OfferId, DraftId: draft.DraftId, Choice: "approve"})
		if err != nil || got.Outcome != api.UC01OutcomeAccepted {
			t.Fatalf("stage approval: %+v %v", got, err)
		}
		earlier = append(earlier, draft.Revision)
	}
	approve(tx, "Use cases")
	for i, stageName := range schedule.Schedule.PendingStages[1:] {
		name := []string{"PumpRequirements", "PumpStructure", "PumpChecks"}[i]
		next.Draft.StageName = stageName
		next.Draft.Files = []bc.SourceFile{{Path: "model/" + name + ".sysml", Contents: "package " + name + " { part component : Pump::Motor; }"}}
		a.AttemptId = name
		_, tx, err := design.Submit(t.Context(), a, next, designCheck)
		if err != nil || tx == nil {
			t.Fatal(stageName, err)
		}
		approve(tx, stageName)
	}
	runs := 0
	stale := false
	providers := dc.FinalProviders{
		Inspect: func(ctx context.Context, sources []bc.UC01WorkingDraftSource) (owner.UC01FinalValidationPlan, error) {
			if len(sources) != 5 {
				t.Fatalf("expected five sources, got %d", len(sources))
			}
			rev := api.UC01RevisionBinding{StageName: "Final validation", RevisionKey: "final", Fingerprint: "assembly"}
			plan := owner.UC01FinalValidationPlan{Assembled: owner.UC01Assembly{CandidateId: "candidate", Revision: rev}, AgreedIds: []string{"pump"}}
			for i, src := range sources {
				if src.Revision != earlier[i] {
					t.Fatal("wrong input revision")
				}
				for _, slice := range slicesForStage(src.Revision.StageName) {
					plan.Assembled.Manifest = append(plan.Assembled.Manifest, owner.UC01AssemblySlice{Slice: slice, SourceRevision: src.Revision})
				}
			}
			plan.Validation = bc.UC01ValidationAttempt{AttemptId: "final", Sequence: 6, Checked: rev, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules, bc.UC01CheckKindComponentCycles, bc.UC01CheckKindRequiredApis}, Disposition: bc.UC01ValidationStatePassed, Completed: &bc.DraftValidationEvent{Sequence: 6, DraftFingerprint: rev.Fingerprint, ChecksPassed: true}}
			plan.TraceEvidence = &owner.UC01FinalTraceEvidence{Checked: rev, AttemptId: "final", Sequence: 6, NeedsTraceable: true, VerificationExpected: true}
			return plan, nil
		},
		Run: func(ctx context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
			runs++
			return owner.UC01AgreedScenario{ScenarioId: id, Request: api.SimulationRequest{ScenarioName: id}, ObservedRevision: r, Disposition: bc.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: true}, nil
		},
	}
	providers.Observe = func(ctx context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
		return owner.UC01AgreedScenario{ScenarioId: id, Request: api.SimulationRequest{ScenarioName: id}, ObservedRevision: r, Disposition: bc.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: !stale}, nil
	}
	finalReview := func(command api.ReviewCommand) api.ReviewReceipt {
		t.Helper()
		// Reconstruct the owner on every call, including after a lost reply.
		routed := dc.NewRoutedReviewHandler(w, dc.NewCheckedReviewHandler(last), dc.NewFinalReviewHandler(w, providers))
		receipt, err := routed(t.Context(), caller, command)
		if err != nil {
			t.Fatal(err)
		}
		return receipt
	}
	read := api.ReadReviewOffer{StageName: "Final validation"}
	presented := finalReview(read)
	if presented.FinalOffer == nil || presented.Offer != nil || len(presented.FinalOffer.Simulations.Results) != 1 {
		t.Fatalf("missing protected evidence: %+v", presented)
	}
	offer := presented.FinalOffer.ApprovalOffer
	decision := api.DecideReviewOffer{Choice: owner.UC01DecisionApprove, OfferId: offer.OfferId, DraftId: offer.Draft.DraftId}
	for _, confirmation := range []*api.UC01FinalConfirmation{nil, {ExpectedBehaviourConfirmed: true, SimplicityConfirmed: true}, {ArchitectureReviewed: true, SimplicityConfirmed: true}, {ArchitectureReviewed: true, ExpectedBehaviourConfirmed: true}} {
		decision.FinalConfirmation = confirmation
		if got := finalReview(decision); got.Outcome != api.UC01OutcomeRejected {
			t.Fatalf("incomplete confirmation accepted: %+v", got)
		}
	}
	decision.FinalConfirmation = &api.UC01FinalConfirmation{ArchitectureReviewed: true, ExpectedBehaviourConfirmed: true, SimplicityConfirmed: true}
	decision.ScenarioDecision = &api.UC01ProtectedScenarioDecision{}
	if got := finalReview(decision); got.Outcome != api.UC01OutcomeRejected {
		t.Fatal("mixed vote accepted")
	}
	decision.ScenarioDecision = nil
	interrupted, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancelledProviders := providers
	cancelledProviders.Observe = func(ctx context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
		cancel()
		return providers.Observe(ctx, r, id)
	}
	cancelledRoute := dc.NewRoutedReviewHandler(w, dc.NewCheckedReviewHandler(last), dc.NewFinalReviewHandler(w, cancelledProviders))
	gotCancelled, _ := cancelledRoute(interrupted, caller, decision)
	if interrupted.Err() == nil || gotCancelled.Outcome == api.UC01OutcomeComplete {
		t.Fatal("cancelled evidence check reported completion")
	}
	if pending, err := design.FinalStatus(t.Context(), a, designCheck); err != nil || pending.Outcome != api.UC01OutcomeQuestion {
		t.Fatalf("cancelled settlement advanced the checkpoint: %+v %v", pending, err)
	}
	stale = true
	if got := finalReview(decision); got.Outcome != api.UC01OutcomeRejected {
		t.Fatal("changed simulation accepted")
	}
	stale = false
	if again := finalReview(read); again.FinalOffer == nil || again.FinalOffer.ApprovalOffer.OfferId != offer.OfferId || runs != 1 {
		t.Fatal("presentation was replaced or simulation repeated")
	}
	if variant == "unchanged" {
		decision.Choice = owner.UC01DecisionWithhold
		decision.FinalConfirmation = nil
	}
	receipt := finalReview(decision)
	want := api.UC01OutcomeComplete
	if variant == "unchanged" {
		want = api.UC01OutcomeQuestion
	}
	if receipt.Outcome != want || receipt.FinalOffer != nil {
		t.Fatalf("settlement %+v", receipt)
	}
	if retry := finalReview(decision); retry != receipt || runs != 1 {
		t.Fatal("lost decision reply did not recover exactly")
	}
	status, err := design.FinalStatus(t.Context(), a, designCheck)
	if err != nil || status.Outcome != want || status.FinalEvidence != nil || status.StageEvidence != nil || status.Reason == "" {
		t.Fatalf("unsafe or stale agent projection: %+v %v", status, err)
	}
	decision.DraftId = "substitution"
	if finalReview(decision).Outcome != api.UC01OutcomeRejected {
		t.Fatal("conflicting retry accepted")
	}
	// Reopening after final review requires a fresh protected decision.
	change := dc.NewCheckedReviewHandler(last)
	reopened, err := change(t.Context(), caller, api.ReopenApprovedStage{ApprovedRevision: earlier[0]})
	if err != nil || reopened.Outcome != api.UC01OutcomeAccepted {
		t.Fatalf("reopen: %+v %v", reopened, err)
	}
	decision.DraftId = offer.Draft.DraftId
	historicalRoute := dc.NewRoutedReviewHandler(w, dc.NewCheckedReviewHandler(last), dc.NewFinalReviewHandler(w, dc.FinalProviders{}))
	if recovered, err := historicalRoute(t.Context(), caller, decision); err != nil || recovered != receipt {
		t.Fatalf("reopening lost the historical settlement: %+v %v", recovered, err)
	}
	if old, _ := design.FinalStatus(t.Context(), a, designCheck); old.Outcome == api.UC01OutcomeComplete {
		t.Fatal("reopened assembly retained final approval")
	}
	earlier = nil
	call.Draft.Files[0].Contents = "package Pump { part def Motor; part def Spare; }"
	a.AttemptId = "revision"
	changed, newReview, err := design.Submit(t.Context(), a, call, designCheck)
	if err != nil || changed.Offered == nil || newReview == nil {
		t.Fatalf("independently reopened correction failed: %+v %v", changed, err)
	}
	if len(changed.Current.Revalidate) != 4 || len(changed.Current.Approved) != 0 {
		t.Fatalf("dependent approvals not reassessed: %+v", changed.Current)
	}
	if r, _ := change(t.Context(), caller, api.DecideReviewOffer{OfferId: got.Offer.OfferId, DraftId: got.Offer.Draft.DraftId, Choice: "approve"}); r.Outcome == api.UC01OutcomeAccepted {
		t.Fatal("stale approval")
	}

	approve(newReview, "Needs")
	next.Draft.StageName = "Use cases"
	next.Draft.Files = []bc.SourceFile{{Path: "model/use.sysml", Contents: "package PumpUseCases { part motor : Pump::Motor; part spare : Pump::Spare; }"}}
	if variant == "unchanged" {
		next.Draft.Files[0].Contents = original
	}
	a.AttemptId = "dependent-revalidation"
	dependent, tx, err := design.Submit(t.Context(), a, next, designCheck)
	if err != nil || tx == nil || dependent.Offered == nil || len(dependent.Offered.Draft.Inputs) != 1 || dependent.Offered.Draft.Inputs[0] != earlier[0] {
		t.Fatalf("changed predecessor blocked dependent revalidation: %+v %v", dependent, err)
	}
	approve(tx, "Use cases")

}

func slicesForStage(name string) []api.UC01ArtifactSlice {
	part := api.UC01ModelPartNeedsAndUseCases
	switch name {
	case "Requirements and verification planning":
		part = api.UC01ModelPartRequirements
	case "Behaviour, architecture and interfaces":
		return []api.UC01ArtifactSlice{{SliceId: "behaviour", ModelPart: api.UC01ModelPartBehaviour}, {SliceId: "interface", ModelPart: api.UC01ModelPartArchitectureAndInterfaces}}
	case "Completed verification cases":
		part = api.UC01ModelPartVerificationCases
	}
	return []api.UC01ArtifactSlice{{SliceId: name, ModelPart: part}}
}

func TestFinalReviewRouteUsesScheduleAndDurableReservation(t *testing.T) {
	ctx := t.Context()
	_, _, writer, caller := finalReviewFixture(t)

	for _, tc := range []struct {
		name  string
		cmd   api.ReviewCommand
		final bool
	}{
		{name: "ordinary stage", cmd: api.ReadReviewOffer{StageName: "Needs"}},
		{name: "scheduled final stage", cmd: api.ReadReviewOffer{StageName: "Final validation"}, final: true},
		{name: "unreserved offer", cmd: api.DecideReviewOffer{OfferId: "final-route", DraftId: "draft-route", Choice: owner.UC01DecisionWithhold}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := writer.FinalReviewRoute(ctx, caller, tc.cmd)
			if err != nil || got != tc.final {
				t.Fatalf("final route = %t, %v; want %t", got, err, tc.final)
			}
		})
	}

	reservation := []byte(`{"withheld":false}`)
	if err := writer.FinalReview(ctx, caller, "", func(designwork.Head, []byte) ([]byte, string, bool, error) {
		return reservation, "final-route", false, nil
	}); err != nil {
		t.Fatal(err)
	}
	decision := api.DecideReviewOffer{OfferId: "final-route", DraftId: "draft-route", Choice: owner.UC01DecisionWithhold}
	if got, err := writer.FinalReviewRoute(ctx, caller, decision); err != nil || !got {
		t.Fatalf("reserved final route = %t, %v", got, err)
	}
	settled := []byte(`{"withheld":true,"decision":{"offerId":"final-route","choice":"withhold"}}`)
	if err := writer.FinalReview(ctx, caller, "final-route", func(designwork.Head, []byte) ([]byte, string, bool, error) {
		return settled, "final-route", true, nil
	}); err != nil {
		t.Fatal(err)
	}

	// A durable final reservation still owns exact historical retries even
	// when upstream reopening leaves no current assembly schedule.
	if _, err := writer.Store.db.ExecContext(ctx, "DELETE FROM project_records WHERE project_id=? AND record_type IN (?, ?)", caller.ProjectId, "design-version", "uc01-draft-stage-schedule"); err != nil {
		t.Fatal(err)
	}
	if got, err := writer.FinalReviewRoute(ctx, caller, decision); err != nil || !got {
		t.Fatalf("historical final route after reopening = %t, %v", got, err)
	}
}

func TestRoutedReviewDoesNotFallBackAfterRouteLookupError(t *testing.T) {
	_, _, writer, caller := finalReviewFixture(t)
	if err := writer.Store.Close(); err != nil {
		t.Fatal(err)
	}
	calls := 0
	ordinary := func(context.Context, api.AuthenticatedCaller, api.ReviewCommand) (api.ReviewReceipt, error) {
		calls++
		return api.ReviewReceipt{Outcome: api.UC01OutcomeAccepted}, nil
	}
	final := func(context.Context, api.AuthenticatedCaller, api.ReviewCommand) (api.ReviewReceipt, error) {
		calls++
		return api.ReviewReceipt{Outcome: api.UC01OutcomeComplete}, nil
	}
	routed := dc.NewRoutedReviewHandler(writer, ordinary, final)
	if _, err := routed(t.Context(), caller, api.ReadReviewOffer{StageName: "Needs"}); err == nil || calls != 0 {
		t.Fatalf("route lookup error fell through: calls=%d err=%v", calls, err)
	}
}

func TestFinalReviewRouteAcceptsOrderedGappedPendingStages(t *testing.T) {
	ctx := t.Context()
	_, _, writer, caller := finalReviewFixture(t)
	schedule := firstSchedule{Version: "gapped-pending", Schedule: bc.UC01DraftStageSchedule{
		EffectiveOrder: []string{"Needs", "Use cases", "Requirements and verification planning", "Behaviour, architecture and interfaces", "Completed verification cases", "Final validation"},
		PendingStages:  []string{"Use cases", "Completed verification cases"},
		FinalStage:     "Final validation",
	}}
	if err := saveRecord(ctx, writer.Store.db, caller.ProjectId, "", "", "design-version", "current", schedule.Version); err != nil {
		t.Fatal(err)
	}
	if err := saveRecord(ctx, writer.Store.db, caller.ProjectId, "", "", "uc01-draft-stage-schedule", "current", schedule); err != nil {
		t.Fatal(err)
	}
	if final, err := writer.FinalReviewRoute(ctx, caller, api.ReadReviewOffer{StageName: "Completed verification cases"}); err != nil || final {
		t.Fatalf("gapped pending stage route = %t, %v; want ordinary route", final, err)
	}
	if final, err := writer.FinalReviewRoute(ctx, caller, api.ReadReviewOffer{StageName: "Final validation"}); err != nil || !final {
		t.Fatalf("final stage route with gapped pending stages = %t, %v", final, err)
	}
	for _, tc := range []struct {
		name    string
		pending []string
	}{
		{name: "reversed", pending: []string{"Completed verification cases", "Use cases"}},
		{name: "duplicate", pending: []string{"Use cases", "Use cases"}},
		{name: "unknown", pending: []string{"Use cases", "Unknown"}},
		{name: "final", pending: []string{"Final validation"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schedule.Version = "invalid-" + tc.name
			schedule.Schedule.PendingStages = tc.pending
			if err := saveRecord(ctx, writer.Store.db, caller.ProjectId, "", "", "design-version", "current", schedule.Version); err != nil {
				t.Fatal(err)
			}
			if err := saveRecord(ctx, writer.Store.db, caller.ProjectId, "", "", "uc01-draft-stage-schedule", "current", schedule); err != nil {
				t.Fatal(err)
			}
			if _, err := writer.FinalReviewRoute(ctx, caller, api.ReadReviewOffer{StageName: "Final validation"}); err == nil {
				t.Fatal("invalid pending schedule was routed")
			}
		})
	}
}

type lostRegistrationAck struct {
	DraftWriter
	t                    *testing.T
	variant              string
	binding              bc.UC01DraftEffectBinding
	key                  bc.UC01DraftWriteKey
	commits, settlements int
	writes, reads        int
	id                   string
}

func (l *lostRegistrationAck) Register(ctx context.Context, a api.AgentAttempt, r bc.UC01DraftValidationRegistration, check firstCheck) error {
	l.writes++
	if l.commits != 1 || l.settlements != 1 || l.binding.Validation != r.Validation || l.key.Exchange.InvocationId != r.Exchange.InvocationId || l.key.EffectId == r.EffectId || l.key.Exchange == r.Exchange {
		l.t.Fatal("registration lost prepared identity or order")
	}
	l.id = r.Validation.AttemptId
	if err := l.DraftWriter.Register(ctx, a, r, check); err != nil {
		return err
	}
	return context.DeadlineExceeded
}

func (l *lostRegistrationAck) ReadRegistration(ctx context.Context, a api.AgentAttempt, q bc.UC01DraftRegistrationRead, check firstCheck) (*bc.UC01DraftRegistrationObservation, error) {
	l.reads++
	read, err := l.DraftWriter.ReadRegistration(ctx, a, q, check)
	if err == nil && l.variant == "provider stale read" {
		stale := "stale"
		read.CurrentDesignVersion = &stale
	}
	return read, err
}

func (l *lostRegistrationAck) CommitObserved(ctx context.Context, a api.AgentAttempt, o DraftObservation, b bc.UC01DraftEffectBinding, u bc.ProjectRecordUpdate, check func() firstCheck) (bc.UC01DraftEffectReceipt, error) {
	l.commits++
	if u.DraftWrite == nil || b.Validation.AttemptId == "" || b.Validation.Sequence != 1 || b.RuleEvidence.AgentAttemptId != a.AttemptId {
		l.t.Fatal("missing original effect or attempt")
	}
	l.binding, l.key = b, *u.DraftWrite
	ids := map[string]bool{}
	for _, x := range []bc.EvidenceExchange{b.Preparation, b.RuleEvidence.AffectedWork, b.RuleEvidence.PolicyRead, l.key.Exchange} {
		if x.InvocationId == "" || x.InvocationId != b.Preparation.InvocationId || x.RequestId == "" || ids[x.RequestId] {
			l.t.Fatal("mixed or repeated exchange")
		}
		ids[x.RequestId] = true
	}
	if l.variant == "provider forged rules" {
		b.RuleEvidence.Rules.Exceptions = []string{"not-issued"}
	}
	receipt, err := l.DraftWriter.CommitObserved(ctx, a, o, b, u, check)
	if l.variant == "provider wrong key" {
		key := l.key
		key.EffectId = "other"
		receipt.RecordWrite = &key
	}
	if l.variant == "provider missing version" {
		receipt.CommittedDesignVersion = nil
	}
	return receipt, err
}

func (l *lostRegistrationAck) ReadCommitted(ctx context.Context, a api.AgentAttempt, id string, r bc.UC01DraftEffectReceipt, check firstCheck) (*bc.UC01WorkingDraftSource, bc.UC01ReviewLedger, error) {
	l.settlements++
	if r.RecordWrite == nil || *r.RecordWrite != l.key || r.CommittedDesignVersion == nil || !sameScenarioValue(r.ProposedEffect, l.binding) {
		l.t.Fatal("mismatched write receipt")
	}
	changed := r
	changed.ProposedEffect.Validation.AttemptId = "stale"
	if _, _, err := l.DraftWriter.ReadCommitted(ctx, a, id, changed, designCheck()); err == nil {
		l.t.Fatal("accepted stale validation on readback")
	}
	return l.DraftWriter.ReadCommitted(ctx, a, id, r, check)
}
