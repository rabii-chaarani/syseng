package designcontrol

import (
	"slices"
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func reviewedDraft(name string, inputs ...api.UC01RevisionBinding) api.UC01Draft {
	return api.UC01Draft{DraftId: "draft-" + name, Revision: api.UC01RevisionBinding{StageName: name, RevisionKey: "rev-" + name, Fingerprint: "fp-" + name}, Slices: []api.UC01ArtifactSlice{{SliceId: name, ModelPart: api.UC01ModelPartRequirements}}, InputsObserved: true, Inputs: inputs}
}

func TestReviewChange(t *testing.T) {
	a := reviewedDraft("A")
	b := reviewedDraft("B", a.Revision)
	c := reviewedDraft("C", b.Revision)
	d := reviewedDraft("D", a.Revision)
	e := reviewedDraft("E", c.Revision)
	order := []string{"A", "B", "C", "D", "E"}
	s := CheckedReview{}
	for _, draft := range []api.UC01Draft{a, b, c, d, e} {
		offer := api.UC01ApprovalOffer{Draft: draft, OfferId: "offer-" + draft.Revision.StageName}
		s.Ledger.Working = append(s.Ledger.Working, draft)
		s.Ledger.CommittedKeys = append(s.Ledger.CommittedKeys, draft.Revision.RevisionKey)
		s.Ledger.Approved = append(s.Ledger.Approved, bc.UC01ApprovedDraft{ReviewedOffer: offer})
	}
	if got := s.review(api.ReopenApprovedStage{ApprovedRevision: b.Revision}); got.Outcome != api.UC01OutcomeAccepted {
		t.Fatal(got)
	}
	changed := b
	changed.Revision.RevisionKey = "new"
	changed.Revision.Fingerprint = "corrected"
	affected, err := s.ReassessCommit(t.Context(), order, changed)
	if err != nil || !slices.Equal(affected, []string{"C", "E"}) || !slices.Equal(s.Ledger.Revalidate, affected) || !s.currentApproval(a.Revision) || !s.currentApproval(d.Revision) || s.currentApproval(b.Revision) || s.currentApproval(c.Revision) || s.Reopened != nil {
		t.Fatalf("%v %+v %v", affected, s, err)
	}
	stale := api.DecideReviewOffer{OfferId: "offer-B", DraftId: b.DraftId, Choice: owner.UC01DecisionApprove}
	s.Validation = bc.UC01ValidationAttempt{AttemptId: "new-check", Sequence: 1, Checked: changed.Revision, CheckedInputs: changed.Inputs, Disposition: bc.UC01ValidationStatePassed, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules}, Completed: &bc.DraftValidationEvent{Sequence: 1, DraftFingerprint: "corrected", ChecksPassed: true}}
	s.Ledger.AttemptIds = []string{"new-check"}
	s.Ledger.LastValidationSequence = 1
	presentation := s.review(api.ReadReviewOffer{StageName: "B"})
	if presentation.Offer == nil || s.review(stale).Outcome != api.UC01OutcomeRejected {
		t.Fatal("stale approval advanced the corrected draft")
	}
	stale.OfferId = presentation.Offer.OfferId
	mixed := stale
	mixed.FinalConfirmation = &api.UC01FinalConfirmation{ArchitectureReviewed: true, ExpectedBehaviourConfirmed: true, SimplicityConfirmed: true}
	if s.review(mixed).Outcome != api.UC01OutcomeRejected || s.Consumed {
		t.Fatal("ordinary vote accepted protected final fields")
	}
	stale.Choice = owner.UC01DecisionWithhold
	if s.review(stale).Outcome != api.UC01OutcomeQuestion {
		t.Fatal("withhold refused")
	}
	for _, kind := range []owner.UC01FeedbackKind{owner.UC01FeedbackKindClearCorrection, owner.UC01FeedbackKindUnresolvedDecision, owner.UC01FeedbackKindAffectsEarlierApproval} {
		result, err := s.ResolveFeedback(t.Context(), order, owner.UC01ReviewFeedback{OfferId: stale.OfferId, Kind: kind, EarlierOfferId: "offer-A"})
		if err != nil {
			t.Fatal(err)
		}
		switch kind {
		case owner.UC01FeedbackKindClearCorrection:
			if result.Outcome != api.UC01OutcomeRetry {
				t.Fatal(result)
			}
		case owner.UC01FeedbackKindUnresolvedDecision:
			if !strings.Contains(result.Reason, "focused") {
				t.Fatal(result)
			}
		default:
			if result.EarlierApproval == nil || result.EarlierApproval.ReviewedOffer.Draft.Revision != a.Revision {
				t.Fatal(result)
			}
		}
	}
}
