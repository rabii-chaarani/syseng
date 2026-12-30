package projectRecords

import (
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func managedFeedbackFixture(t *testing.T) (*PolicyStore, api.AgentAttempt, DraftWriter, DraftObservation, bc.UC01WorkingDraftSource, bc.UC01DraftValidationRegistration, bc.UC01ValidationAttempt) {
	t.Helper()
	ctx := t.Context()
	s, a, w, o := draftFixture(t)
	src, err := w.Edit(o)(ctx, a, designCheck)
	if err != nil {
		t.Fatal(err)
	}
	v, err := readRecord[string](ctx, s.db, "proj", "", "", "design-version", "current")
	if err != nil || v == nil {
		t.Fatal(err)
	}
	reg := bc.UC01DraftValidationRegistration{Exchange: bc.EvidenceExchange{InvocationId: "i", RequestId: "register"}, EffectId: "validation", ExpectedDesignVersion: *v, Source: *src, Validation: bc.UC01DraftValidationIdentity{AttemptId: "check", Sequence: 1}}
	if err := w.Register(ctx, a, reg, designCheck()); err != nil {
		t.Fatal(err)
	}
	validation := bc.UC01ValidationAttempt{AttemptId: "check", Sequence: 1, Checked: src.Revision, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules}, Disposition: bc.UC01ValidationStatePassed, Completed: &bc.DraftValidationEvent{DraftFingerprint: src.Revision.Fingerprint, Sequence: 1, ChecksPassed: true}}
	return s, a, w, o, *src, reg, validation
}

func TestManagedDraftReview(t *testing.T) {
	ctx := t.Context()
	s, _, w, _, src, reg, validation := managedFeedbackFixture(t)
	handler := dc.NewCheckedReviewHandler(dc.RegisteredReviewTransaction(reg, validation, w.Review))
	caller := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, ProjectId: "proj", PrincipalId: "engineer"}
	other := caller
	other.PrincipalId = "other"
	read := api.ReadReviewOffer{StageName: "Needs"}
	if got, _ := handler(ctx, other, read); got.Offer != nil {
		t.Fatal("foreign engineer")
	}
	got, err := handler(ctx, caller, read)
	if err != nil || got.Offer == nil {
		t.Fatalf("missing offer %+v %v", got, err)
	}
	decide := api.DecideReviewOffer{OfferId: got.Offer.OfferId, DraftId: got.Offer.Draft.DraftId, Choice: "approve"}
	if r, err := handler(ctx, caller, decide); err != nil || r.Outcome != api.UC01OutcomeAccepted {
		t.Fatalf("approval %+v %v", r, err)
	}
	if r, _ := handler(ctx, caller, decide); r.Outcome == api.UC01OutcomeAccepted {
		t.Fatal("second approval")
	}
	if r, err := handler(ctx, caller, api.ReopenApprovedStage{ApprovedRevision: src.Revision}); err != nil || r.Outcome != api.UC01OutcomeAccepted {
		t.Fatalf("current approval could not be reopened: %+v %v", r, err)
	}
	if r, _ := handler(ctx, caller, api.ReopenApprovedStage{ApprovedRevision: src.Revision}); r.Outcome == api.UC01OutcomeAccepted {
		t.Fatal("duplicate reopening")
	}
	schedule, err := readRecord[firstSchedule](ctx, s.db, "proj", "", "", "uc01-draft-stage-schedule", "current")
	if err != nil || schedule == nil || schedule.Schedule.PendingStages[0] != "Use cases" {
		t.Fatal("approval did not move schedule")
	}
}

func TestManagedFeedback(t *testing.T) {
	ctx := t.Context()
	s, a, w, o, src, reg, validation := managedFeedbackFixture(t)
	caller := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, ProjectId: "proj", PrincipalId: "engineer"}
	review := func(cmd api.ReviewCommand) api.ReviewReceipt {
		t.Helper()
		handler := dc.NewCheckedReviewHandler(dc.RegisteredReviewTransaction(reg, validation, w.Review))
		r, err := handler(ctx, caller, cmd)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	got := review(api.ReadReviewOffer{StageName: "Needs"})
	if got.Offer == nil {
		t.Fatal("missing offer")
	}
	q := bc.UC01DraftPreparationRead{StageName: "Needs", Exchange: reg.Exchange}
	before, err := w.DraftHead(ctx, a, q, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	o.Commit.ExpectedPrevious = &src.Revision
	o.Commit.ExpectedDesignVersion = before.Version
	o.Draft.Revision.RevisionKey = "prepared"
	prepare := func() error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		return persistDraft(ctx, &draftWriteTracker{tx: tx}, preparedDraft{Attempt: a, Observation: o}, "new-version")
	}
	if err := prepare(); err != nil {
		t.Fatalf("valid candidate before feedback: %v", err)
	}
	cmd := api.DecideReviewOffer{Choice: "withhold", OfferId: got.Offer.OfferId, DraftId: got.Offer.Draft.DraftId, FeedbackKind: "unresolvedDecision"}
	if r := review(cmd); r.Outcome != api.UC01OutcomeQuestion || !strings.Contains(r.Reason, "focused") {
		t.Errorf("missing focused question: %+v", r)
	}
	if _, err := w.DraftHead(ctx, a, q, designCheck()); err == nil {
		t.Error("unresolved feedback permitted preparation")
	}
	if err := prepare(); err == nil {
		t.Error("pre-prepared edit bypassed feedback")
	}
	replacement := reg
	replacement.EffectId = "new"
	replacement.Validation.AttemptId = "later"
	replacement.Validation.Sequence++
	replacement.ExpectedDesignVersion = before.Version
	if err := w.Register(ctx, a, replacement, designCheck()); err == nil {
		t.Fatal("fresh registration invalidated pending clarification")
	}
	hold, err := readRecord[designwork.Correction](ctx, s.db, "proj", "", "", correctionRecord, "current")
	if err != nil || hold == nil {
		t.Fatal("missing hold", err)
	}
	cmd.FeedbackKind = "clearCorrection"
	for _, which := range []string{"policy", "version", "decision"} {
		stale := *hold
		switch which {
		case "policy":
			stale.Authority.PolicyRevision = "superseded"
		case "version":
			stale.Version = "superseded"
		case "decision":
			stale.Decision = []byte("{}")
		}
		if err := saveRecord(ctx, s.db, "proj", "", "", correctionRecord, "current", stale); err != nil {
			t.Fatal(err)
		}
		h := dc.NewCheckedReviewHandler(dc.RegisteredReviewTransaction(reg, validation, w.Review))
		if got, err := h(ctx, caller, cmd); err == nil && got.Outcome == api.UC01OutcomeRetry {
			t.Fatalf("clarified despite mismatched %s", which)
		}
	}
	if err := saveRecord(ctx, s.db, "proj", "", "", correctionRecord, "current", *hold); err != nil {
		t.Fatal(err)
	}
	cmd.DraftId = "wrong"
	if r := review(cmd); r.Outcome != api.UC01OutcomeRejected {
		t.Error("clarified a different draft")
	}
	cmd.DraftId = got.Offer.Draft.DraftId
	if r := review(cmd); r.Outcome != api.UC01OutcomeRetry {
		t.Fatalf("clarification not retained: %+v", r)
	}
	after, err := w.DraftHead(ctx, a, q, designCheck())
	if err != nil || after.Correction == nil || after.Correction.Target != src.Revision {
		t.Fatal("correction missing after retry", err)
	}
	if r := review(cmd); r.Outcome != api.UC01OutcomeRejected {
		t.Error("replayed resolution")
	}
}
