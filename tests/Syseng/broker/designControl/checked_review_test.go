package designcontrol_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	vote "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func reviewFixture() (api.AuthenticatedCaller, *dc.CheckedReview) {
	caller := api.AuthenticatedCaller{PrincipalId: "e", ProjectId: "p", Role: api.CallerRoleEngineer}
	input := api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "n1", Fingerprint: "n"}
	rev := api.UC01RevisionBinding{StageName: "Requirements", RevisionKey: "r1", Fingerprint: "fp"}
	draft := api.UC01Draft{DraftId: "d", Revision: rev, InputsObserved: true, Inputs: []api.UC01RevisionBinding{input}, Slices: []api.UC01ArtifactSlice{{SliceId: "slice", ModelPart: api.UC01ModelPartRequirements}}}
	return caller, &dc.CheckedReview{Reviewer: caller, Ledger: bc.UC01ReviewLedger{Working: []api.UC01Draft{draft}, AttemptIds: []string{"o"}, LastValidationSequence: 1, Approved: []bc.UC01ApprovedDraft{{ReviewedOffer: api.UC01ApprovalOffer{OfferId: "prior", Draft: api.UC01Draft{Revision: input}}}}},
		Validation: bc.UC01ValidationAttempt{AttemptId: "o", Sequence: 1, Checked: rev, CheckedInputs: []api.UC01RevisionBinding{input}, Disposition: bc.UC01ValidationStatePassed, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules}, Completed: &bc.DraftValidationEvent{Sequence: 1, DraftFingerprint: "fp", ChecksPassed: true}}}
}

func TestCheckedReview(t *testing.T) {
	for _, mode := range []string{"approve", "withhold", "revised", "input", "prior changed", "failed", "wrong reviewer", "wrong project", "wrong role", "stale id", "architecture", "reopen", "rejected commit"} {
		t.Run(mode, func(t *testing.T) {
			caller, state := reviewFixture()
			calls := 0
			handle := dc.NewCheckedReviewHandler(func(ctx context.Context, who api.AuthenticatedCaller, apply func(*dc.CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error) {
				calls++
				if mode == "rejected commit" && calls > 1 {
					return api.ReviewReceipt{Outcome: api.UC01OutcomeAccepted}, errors.New("write failed")
				}
				return apply(state), nil
			})
			offer, err := handle(t.Context(), caller, api.ReadReviewOffer{StageName: "Requirements"})
			if err != nil || offer.Offer == nil || offer.Offer.OfferId != "o" {
				t.Fatalf("offer %#v %v", offer, err)
			}
			offer.Offer.Draft.Inputs[0].Fingerprint = "tamper"
			cmd := api.DecideReviewOffer{OfferId: "o", DraftId: "d", Choice: vote.UC01DecisionApprove}
			switch mode {
			case "withhold":
				cmd.Choice = vote.UC01DecisionWithhold
			case "revised":
				state.Ledger.Working[0].Revision.Fingerprint = "changed"
			case "input":
				state.Ledger.Working[0].Inputs[0].Fingerprint = "changed"
			case "prior changed":
				state.Ledger.Approved[0].ReviewedOffer.Draft.Revision.Fingerprint = "changed"
			case "failed":
				state.Validation.Completed.ChecksPassed = false
			case "wrong reviewer":
				caller.PrincipalId = "other"
			case "wrong project":
				caller.ProjectId = "other"
			case "wrong role":
				caller.Role = api.CallerRoleAgent
			case "stale id":
				cmd.OfferId = "old"
			case "architecture":
				state.Ledger.Working[0].Slices[0].ModelPart = api.UC01ModelPartArchitectureAndInterfaces
			}
			got, err := handle(t.Context(), caller, cmd)
			if mode == "approve" || mode == "reopen" {
				if err != nil || got.Outcome != api.UC01OutcomeAccepted || len(state.Ledger.Approved) != 2 {
					t.Fatalf("approval %+v %v", got, err)
				}
				again, _ := handle(t.Context(), caller, cmd)
				if again.Outcome == api.UC01OutcomeAccepted || len(state.Ledger.Approved) != 2 {
					t.Fatal("replayed approval")
				}
				if mode == "reopen" {
					rev := state.Ledger.Approved[1].ReviewedOffer.Draft.Revision
					stale := rev
					stale.Fingerprint = "old"
					bad, _ := handle(t.Context(), caller, api.ReopenApprovedStage{ApprovedRevision: stale})
					if bad.Outcome == api.UC01OutcomeAccepted || len(state.Ledger.Approved) != 2 {
						t.Fatal("stale reopen changed approval")
					}
					reopened, err := handle(t.Context(), caller, api.ReopenApprovedStage{ApprovedRevision: rev})
					if err != nil || reopened.Outcome != api.UC01OutcomeAccepted || state.Reopened == nil || *state.Reopened != rev {
						t.Fatalf("reopen %+v %v", reopened, err)
					}
				}
				return
			}
			if mode == "wrong role" && calls != 1 {
				t.Error("agent reached review transaction")
			}
			if mode == "withhold" && got.Outcome != api.UC01OutcomeQuestion {
				t.Error("missing withholding")
			}
			if got.Outcome == api.UC01OutcomeAccepted || len(state.Ledger.Approved) != 1 || state.Ledger.Approved[0].ReviewedOffer.OfferId != "prior" {
				t.Fatalf("invalid decision exposed approval %+v", got)
			}
		})
	}
}

func TestCheckedReviewSettlement(t *testing.T) {
	caller, state := reviewFixture()
	var mu sync.Mutex
	var version uint64
	var fail bool
	handle := dc.NewCheckedReviewHandler(dc.ReviewTransactionFor(
		func(_ context.Context, _ api.AuthenticatedCaller) (dc.CheckedReview, uint64, error) {
			mu.Lock()
			defer mu.Unlock()
			return *state, version, nil
		}, func(_ context.Context, _ api.AuthenticatedCaller, expected uint64, next dc.CheckedReview) error {
			mu.Lock()
			defer mu.Unlock()
			if fail || expected != version {
				return errors.New("conflict")
			}
			version++
			state = &next
			return nil
		}))
	if r, err := handle(t.Context(), caller, api.ReadReviewOffer{StageName: "Requirements"}); err != nil || r.Offer == nil {
		t.Fatal(r, err)
	}
	cmd := api.DecideReviewOffer{OfferId: "o", DraftId: "d", Choice: vote.UC01DecisionApprove}
	fail = true
	if r, err := handle(t.Context(), caller, cmd); err == nil || r.Outcome == api.UC01OutcomeAccepted || state.Consumed {
		t.Fatal("failed settlement escaped", r)
	}
	fail = false
	results := make(chan api.ReviewReceipt, 16)
	for range cap(results) {
		go func() { r, _ := handle(t.Context(), caller, cmd); results <- r }()
	}
	accepted := 0
	for range cap(results) {
		if (<-results).Outcome == api.UC01OutcomeAccepted {
			accepted++
		}
	}
	if accepted != 1 || version != 2 || len(state.Ledger.Approved) != 2 {
		t.Fatal(accepted, version, state)
	}
}
