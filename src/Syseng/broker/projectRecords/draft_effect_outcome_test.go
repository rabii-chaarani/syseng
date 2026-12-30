package projectRecords

import (
	"context"
	"errors"
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDraftGatewayDoesNotInferDenialFromRecordError(t *testing.T) {
	_, a, _, _ := draftFixture(t)
	a.ProfileId = "claude-code"
	a.ActualRoute = a.Operation
	ioErr := errors.New("injected Records I/O failure")
	op := gateway.DraftOperation{Enabled: true, Apply: func(context.Context, api.AgentAttempt, func() firstCheck) (*bc.UC01WorkingDraftSource, error) {
		return nil, ioErr
	}}

	source, report, err := runDraftGateway(t, a, op)
	if !errors.Is(err, ioErr) || source != nil {
		t.Fatalf("error result = (%v, %v), want injected Records error and no source", source, err)
	}
	if len(report.EffectOutcomes) != 0 {
		t.Fatalf("I/O failure reported as an effect outcome: %+v", report.EffectOutcomes)
	}
}

func TestDraftWriteDispositionStaleSuppression(t *testing.T) {
	_, a, w, o := draftFixture(t)
	versionBefore, err := readRecord[string](t.Context(), w.Store.db, "proj", "", "", "design-version", "current")
	if err != nil || versionBefore == nil {
		t.Fatalf("initial version: %v %v", versionBefore, err)
	}
	o.Commit.ExpectedDesignVersion = "stale"
	source, disposition, err := w.EditWithDisposition(o)(t.Context(), a, designCheck)
	if disposition != bc.UC01DraftWriteDispositionNoAttempt || err == nil || source != nil {
		t.Fatalf("stale write = (%v, %q, %v)", source, disposition, err)
	}
	versionAfter, err := readRecord[string](t.Context(), w.Store.db, "proj", "", "", "design-version", "current")
	if err != nil || versionAfter == nil || *versionAfter != *versionBefore {
		t.Fatalf("stale write changed current version: %v %v", versionAfter, err)
	}
}

func TestDraftWriteDispositionAuthorityDenial(t *testing.T) {
	_, a, w, o := draftFixture(t)
	o.Work.ModelingPatterns = []string{"danger"}
	source, disposition, err := w.EditWithDisposition(o)(t.Context(), a, designCheck)
	if disposition != bc.UC01DraftWriteDispositionNoAttempt || !errors.Is(err, designwork.ErrDraftPermissionDenied) || source != nil {
		t.Fatalf("authority denial = (%v, %q, %v)", source, disposition, err)
	}
}

func TestDraftWriteDispositionFailedRollback(t *testing.T) {
	ctx := t.Context()
	store, a, w, o := draftFixture(t)
	source, err := w.Edit(o)(ctx, a, designCheck)
	if err != nil || source == nil {
		t.Fatalf("initial draft: %v %v", source, err)
	}
	version, err := readRecord[string](ctx, store.db, "proj", "", "", "design-version", "current")
	if err != nil || version == nil {
		t.Fatalf("version: %v %v", version, err)
	}
	reviewer := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, ProjectId: "proj", PrincipalId: "engineer"}
	scope := bc.UC01ScenarioReviewScope{Reviewer: reviewer, Offer: api.UC01ApprovalOffer{OfferId: "offer", Draft: o.Draft}}
	terms := bc.UC01EarlyScenarioTerms{Base: source.Base, OverlaySnapshotId: "overlay", ClosureFingerprint: "closure",
		Request: api.SimulationRequest{ScenarioName: "Pump::Start"}, BoundInputs: "speed=2", ExpectedBehaviour: "running"}
	checked := bc.UC01CheckedScenarioOffer{Scope: scope, ValidationSequence: 1,
		Proposal: bc.UC01EarlyScenarioProposal{Reviewer: reviewer, Terms: terms},
		Verified: bc.UC01VerifiedEarlyScenario{Revision: source.Revision, Terms: terms}}
	record := bc.UC01ScenarioAgreementRecord{Review: scope, CheckedOffer: &checked}
	if err := saveRecord(ctx, store.db, "proj", "", "", scenarioReviewKind, "Needs", record); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(`CREATE TRIGGER fail_scenario_retirement BEFORE INSERT ON project_records
WHEN NEW.record_type='uc01-scenario-review' AND NEW.record_key='Needs'
BEGIN SELECT RAISE(ABORT, 'injected retirement failure'); END`); err != nil {
		t.Fatal(err)
	}
	next := o
	next.Commit.ExpectedDesignVersion = *version
	next.Commit.ExpectedPrevious = &source.Revision
	next.Commit.Source.Overlay = []bc.SourceFile{{Path: "model/main.sysml", Contents: "package Pump { part def Spare; }"}}
	next.Draft.Revision.RevisionKey = "r2"
	next.Draft.Revision.Fingerprint = draftDigest(draftJSON(t, next.Commit.Source.Overlay))
	next.Commit.Source.Revision = next.Draft.Revision
	next.Work.Candidate.Fingerprint = next.Draft.Revision.Fingerprint

	before, err := readRecord[bc.UC01ReviewLedger](ctx, store.db, "proj", "", "", designRecord, "current")
	if err != nil || before == nil {
		t.Fatal("missing committed ledger", err)
	}
	after, ok := designwork.WorkingSuccessor(*before, next)
	if !ok {
		t.Fatal("invalid replacement")
	}
	notice := bc.UC01ScenarioAgreementRetirement{Previous: scope, Cause: bc.UC01ScenarioRetirementCauseSuperseded}
	next.Reassessment = &designwork.Reassessment{Before: *before, After: after, ScenarioUpdates: &bc.UC01ScenarioAgreementUpdates{
		Changes:       []bc.UC01ScenarioAgreementChange{{Expected: &scope, RetireAgreement: &notice}},
		CheckedOffers: []bc.UC01CheckedScenarioOffer{checked}, RetirementWitnesses: []bc.UC01ScenarioAgreementRetirement{notice},
	}}
	updated, disposition, err := w.EditWithDisposition(next)(ctx, a, designCheck)
	if disposition != bc.UC01DraftWriteDispositionFailed || err == nil || !strings.Contains(err.Error(), "injected retirement failure") || updated != nil {
		t.Fatalf("retirement failure = (%v, %q, %v)", updated, disposition, err)
	}
	retained, err := readRecord[bc.UC01ScenarioAgreementRecord](ctx, store.db, "proj", "", "", scenarioReviewKind, "Needs")
	currentVersion, versionErr := readRecord[string](ctx, store.db, "proj", "", "", "design-version", "current")
	if err != nil || versionErr != nil || retained == nil || retained.RetiredBy != nil || currentVersion == nil || *currentVersion != *version {
		t.Fatalf("rollback did not preserve scenario and version: %+v %v %v %v", retained, currentVersion, err, versionErr)
	}
}

func TestDraftWriteDispositionUnknownCommitReconcile(t *testing.T) {
	ctx := t.Context()
	_, a, w, o := draftFixture(t)
	prepared, err := w.Prepare(ctx, a, o, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	lostAck := errors.New("injected lost commit acknowledgement")
	disposition, err := w.commitWithDispositionUsing(ctx, a, prepared, designCheck(), func(write *draftWriteTracker) error {
		if err := write.tx.Commit(); err != nil {
			return err
		}
		return lostAck
	})
	if disposition != bc.UC01DraftWriteDispositionUnknown || !errors.Is(err, lostAck) {
		t.Fatalf("lost commit = (%q, %v)", disposition, err)
	}
	if _, err := w.Prepare(ctx, a, o, designCheck()); err == nil {
		t.Fatal("unknown commit did not preserve its pending fence")
	}
	source, err := w.Reconcile(ctx, a, o.Draft.DraftId, designCheck())
	if err != nil || source == nil || source.Revision != o.Draft.Revision {
		t.Fatalf("reconcile = (%+v, %v)", source, err)
	}
	replay, disposition, err := w.EditWithDisposition(o)(ctx, a, designCheck)
	if disposition != bc.UC01DraftWriteDispositionNoAttempt || err == nil || replay != nil {
		t.Fatalf("replay after reconciliation = (%v, %q, %v)", replay, disposition, err)
	}
}

func TestDraftWriteDispositionCommittedReadbackUnavailable(t *testing.T) {
	ctx := t.Context()
	_, a, w, o := draftFixture(t)
	checks := 0
	source, disposition, err := w.EditWithDisposition(o)(ctx, a, func() firstCheck {
		checks++
		if checks == 3 {
			if closeErr := w.Store.Close(); closeErr != nil {
				t.Fatalf("close after commit: %v", closeErr)
			}
		}
		return designCheck()
	})
	if disposition != bc.UC01DraftWriteDispositionCommitted || err == nil || source != nil || checks != 3 {
		t.Fatalf("readback loss = (%v, %q, %v), check calls %d", source, disposition, err, checks)
	}
	store, err := OpenPolicyStore(ctx, w.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	w.Store = store
	a = designAttempt(t, store)
	if _, err := w.Prepare(ctx, a, o, designCheck()); err == nil {
		t.Fatal("unread committed draft did not preserve its pending fence")
	}
	source, err = w.Reconcile(ctx, a, o.Draft.DraftId, designCheck())
	if err != nil || source == nil || source.Revision != o.Draft.Revision {
		t.Fatalf("exact reconcile = (%+v, %v)", source, err)
	}
}

func TestDraftWriteDispositionCommittedSuccess(t *testing.T) {
	ctx := t.Context()
	store, a, w, o := draftFixture(t)
	source, disposition, err := w.EditWithDisposition(o)(ctx, a, designCheck)
	if disposition != bc.UC01DraftWriteDispositionCommitted || err != nil || source == nil || source.Revision != o.Draft.Revision {
		t.Fatalf("commit = (%+v, %q, %v)", source, disposition, err)
	}
	version, err := readRecord[string](ctx, store.db, "proj", "", "", "design-version", "current")
	if err != nil || version == nil {
		t.Fatalf("version after commit: %v %v", version, err)
	}
	if replay, disposition, err := w.EditWithDisposition(o)(ctx, a, designCheck); disposition != bc.UC01DraftWriteDispositionNoAttempt || err == nil || replay != nil {
		t.Fatalf("replay = (%v, %q, %v)", replay, disposition, err)
	}
	after, err := readRecord[string](ctx, store.db, "proj", "", "", "design-version", "current")
	if err != nil || after == nil || *after != *version {
		t.Fatalf("replay changed version: %v %v", after, err)
	}
}

type pendingDraftRecords struct {
	DraftWriter
	snapshot string
}

func (p pendingDraftRecords) DraftHead(context.Context, api.AgentAttempt, bc.UC01DraftPreparationRead, first.Check) (designwork.Head, error) {
	return designwork.Head{}, &designwork.PendingFeedback{Snapshot: p.snapshot}
}

func TestDraftGatewayDoesNotClaimQuestionBeforeWrite(t *testing.T) {
	_, a, _, _ := draftFixture(t)
	a.ProfileId = "claude-code"
	a.ActualRoute = a.Operation
	call := api.DesignCall{Draft: &owner.DraftProposal{StageName: "Needs", BaseRevision: "snapshot", Files: []bc.SourceFile{{Path: "model/main.sysml", Contents: "package Pump {}"}}}}
	operation, fingerprint, err := gateway.BindDesignDraft(call)
	if err != nil {
		t.Fatal(err)
	}
	a.Operation = operation
	a.RequestFingerprint = &fingerprint
	design := dc.GovernedDesign{
		Enabled: true, Records: pendingDraftRecords{snapshot: "snapshot"},
		Open: func(context.Context, []bc.UC01WorkingDraftSource, []bc.SourceFile) (designwork.Session, error) {
			t.Fatal("pending feedback should stop before opening the draft")
			return designwork.Session{}, nil
		},
	}

	observed := make(chan api.AgentAttempt, 1)
	observed <- a
	reports := make(chan api.AttemptReport, 1)
	results := make(chan *bc.ProjectRecordsResult, 1)
	results <- &bc.ProjectRecordsResult{Policy: &bc.StoredAttemptPolicy{
		ProjectId: a.Caller.ProjectId, AttemptId: a.AttemptId, Operation: a.Operation,
		PolicyRevision: "p1", Workflow: "NativeDesign", Step: "Design", RequiredTool: a.Operation,
		RequiredStep: "Design", StepPermits: true,
	}}
	g := gateway.OperationGateway{
		Records:       bc.ProjectRecordsPortPeer{Selection: make(chan *bc.RecordSelection, 1), Records: results},
		BindAgentCall: gateway.BindDesignDraft,
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
	}
	stage, review, err := g.SubmitDesign(t.Context(), api.HostObservationPort{Observed: observed, Report: reports}, api.AgentDispatch{Attempt: a, Request: call}, design)
	if err != nil || stage.Outcome != api.UC01OutcomeQuestion || review != nil {
		t.Fatalf("question submission = (%+v, %v, %v)", stage, review, err)
	}
	if report := <-reports; len(report.EffectOutcomes) != 0 {
		t.Fatalf("pre-write question reported an effect: %+v", report.EffectOutcomes)
	}
}

func TestDraftGatewayCommitsOnceAndBlocksReplay(t *testing.T) {
	store, a, w, o := draftFixture(t)
	a.ProfileId = "claude-code"
	a.ActualRoute = a.Operation
	op := gateway.DraftOperation{Enabled: true, Apply: w.Edit(o)}
	firstSource, firstReport, err := runDraftGateway(t, a, op)
	if err != nil || firstSource == nil || len(firstReport.EffectOutcomes) != 1 || firstReport.EffectOutcomes[0] != "effect produced" {
		t.Fatalf("first gateway write = (%+v, %+v, %v)", firstSource, firstReport, err)
	}
	version, err := readRecord[string](t.Context(), store.db, "proj", "", "", "design-version", "current")
	if err != nil || version == nil {
		t.Fatalf("first version: %v %v", version, err)
	}
	secondSource, secondReport, err := runDraftGateway(t, a, op)
	if err == nil || secondSource != nil || len(secondReport.EffectOutcomes) != 0 {
		t.Fatalf("replayed gateway write = (%+v, %+v, %v)", secondSource, secondReport, err)
	}
	after, err := readRecord[string](t.Context(), store.db, "proj", "", "", "design-version", "current")
	if err != nil || after == nil || *after != *version {
		t.Fatalf("replay changed version: %v %v", after, err)
	}
}

func runDraftGateway(t *testing.T, a api.AgentAttempt, op gateway.DraftOperation) (*bc.UC01WorkingDraftSource, api.AttemptReport, error) {
	t.Helper()
	observed := make(chan api.AgentAttempt, 1)
	observed <- a
	reports := make(chan api.AttemptReport, 1)
	results := make(chan *bc.ProjectRecordsResult, 1)
	results <- &bc.ProjectRecordsResult{Policy: &bc.StoredAttemptPolicy{
		ProjectId: a.Caller.ProjectId, AttemptId: a.AttemptId, Operation: a.Operation,
		PolicyRevision: "p1", Workflow: "NativeDesign", Step: "Design", RequiredTool: a.Operation,
		RequiredStep: "Design", StepPermits: true,
	}}
	g := gateway.OperationGateway{
		Records:       bc.ProjectRecordsPortPeer{Selection: make(chan *bc.RecordSelection, 1), Records: results},
		BindAgentCall: func(api.AgentCall) (string, string, error) { return a.Operation, *a.RequestFingerprint, nil },
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
	}
	source, err := g.HandleDraft(t.Context(), api.HostObservationPort{Observed: observed, Report: reports}, api.AgentDispatch{Attempt: a, Request: api.DesignCall{}}, op)
	return source, <-reports, err
}

func TestDraftGatewayPreservesCommitWhenReadbackFails(t *testing.T) {
	store, a, w, o := draftFixture(t)
	a.ProfileId = "claude-code"
	a.ActualRoute = a.Operation
	if _, err := store.db.Exec(`CREATE TRIGGER hold_pending BEFORE DELETE ON project_records
		WHEN OLD.record_type='uc01-draft-pending' BEGIN SELECT RAISE(ABORT, 'readback unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	source, report, err := runDraftGateway(t, a, gateway.DraftOperation{Enabled: true, Apply: w.Edit(o)})
	if err == nil || source != nil || len(report.EffectOutcomes) != 1 || report.EffectOutcomes[0] != "effect produced" {
		t.Fatalf("lost readback obscured commit: source=%v report=%+v err=%v", source, report, err)
	}
	if _, err = store.db.Exec("DROP TRIGGER hold_pending"); err != nil {
		t.Fatal(err)
	}
	got, err := w.Reconcile(t.Context(), a, o.Draft.DraftId, designCheck())
	if err != nil || got == nil || got.Revision != o.Draft.Revision {
		t.Fatalf("missing committed source after failed readback: %+v %v", got, err)
	}
}

func TestDraftWriteMismatchSuppressesPermissionClaim(t *testing.T) {
	_, a, w, o := draftFixture(t)
	prepared, err := w.Prepare(t.Context(), a, o, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	// Replay the prepared work against a separately provisioned, denying authority.
	replacement, path, anchor := installedRules(t, []installedDraftRule{
		{"allow", "allow", "element", "Pump", ""},
		{"deny", "prohibit", "element", "Pump", ""},
	})
	a = designAttempt(t, replacement)
	w = DraftWriter{Store: replacement, Path: path, Anchor: anchor}
	if err := saveRecord(t.Context(), replacement.db, "proj", "", "", "design-version", "current", "original"); err != nil {
		t.Fatal(err)
	}
	disposition, err := w.commitWithDisposition(t.Context(), a, prepared, designCheck())
	if disposition != bc.UC01DraftWriteDispositionNoAttempt || err == nil || errors.Is(err, designwork.ErrDraftPermissionDenied) {
		t.Fatalf("unmatched authority produced a rule decision: %q %v", disposition, err)
	}
	if got, err := readRecord[string](t.Context(), replacement.db, "proj", "", "", "design-version", "current"); err != nil || got == nil || *got != "original" {
		t.Fatal("suppressed attempt changed the design version")
	}
}

func TestDraftRejectsOmittedDependentRetirement(t *testing.T) {
	store, _, _, o := draftFixture(t)
	dependent := o.Draft
	dependent.Revision.StageName = "Use cases"
	scope := bc.UC01ScenarioReviewScope{Offer: api.UC01ApprovalOffer{OfferId: "live", Draft: dependent}}
	record := bc.UC01ScenarioAgreementRecord{Review: scope}
	if err := saveRecord(t.Context(), store.db, "proj", "", "", scenarioReviewKind, "Use cases", record); err != nil {
		t.Fatal(err)
	}
	before := bc.UC01ReviewLedger{Working: []api.UC01Draft{o.Draft, dependent}, CommittedKeys: []string{"r1"}}
	after := before
	after.CommittedKeys = []string{"r1", "r2"}
	after.Revalidate = []string{"Use cases"}
	for _, projection := range []*designwork.Reassessment{nil, {Before: before, After: after}} {
		err := retireSupersededScenarios(t.Context(), store.db, "proj", &o.Draft.Revision, projection, before, after, []string{"Needs", "Use cases"})
		if err == nil {
			t.Fatalf("accepted omission of a newly revalidated dependent: %+v", projection)
		}
	}
}

func TestPreparedRuleChangeCannotClaimDenial(t *testing.T) {
	_, a, w, o := draftFixture(t)
	id, rules, err := w.DraftRules(t.Context(), a, o.Work, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	x := func(q string) bc.EvidenceExchange { return bc.EvidenceExchange{InvocationId: "original", RequestId: q} }
	b := bc.UC01DraftEffectBinding{Preparation: x("read"), Candidate: o.Work.Candidate, Successor: o.Draft.Revision, Validation: bc.UC01DraftValidationIdentity{AttemptId: "check", Sequence: 1},
		RuleEvidence: bc.UC01DraftRuleEvidence{AgentAttemptId: a.AttemptId, Authority: id, Rules: rules, AffectedWork: x("work"), PolicyRead: x("policy")}}
	u := bc.ProjectRecordUpdate{Caller: a.Caller, Design: &bc.UC01ReviewLedger{Working: []api.UC01Draft{o.Draft}}, DraftWrite: &bc.UC01DraftWriteKey{EffectId: "edit", Exchange: x("write")}, WorkingDraftSourceCommit: &o.Commit, DraftRuleAuthority: &id}
	store, path, anchor := installedRules(t, []installedDraftRule{{"prohibition", "prohibit", "element", "Pump", ""}})
	w = DraftWriter{Store: store, Path: path, Anchor: anchor}
	replacement := designAttempt(t, store)
	if replacement.AttemptId != a.AttemptId || replacement.Caller != a.Caller {
		t.Fatal("attempt changed")
	}
	receipt, err := w.CommitObserved(t.Context(), replacement, o, b, u, designCheck)
	if err == nil || errors.Is(err, designwork.ErrDraftPermissionDenied) || receipt.Write != bc.UC01DraftWriteDispositionNoAttempt {
		t.Fatalf("changed policy became a permission verdict: %s %v", receipt.Write, err)
	}
}
