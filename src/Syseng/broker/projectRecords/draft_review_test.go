package projectRecords

import (
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestManagedDraftReview(t *testing.T) {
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
