package designcontrol

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	vote "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CheckedReview is private to the review owner. A fresh registered validation
// starts a new review with no presentation or decision.
type CheckedReview struct {
	order            []string
	AwaitingFeedback bool
	EarlierRevision  *api.UC01RevisionBinding
	Scenario         *bc.UC01ScenarioAgreementRecord
	Reviewer         api.AuthenticatedCaller
	Ledger           bc.UC01ReviewLedger
	Validation       bc.UC01ValidationAttempt
	Presented        *api.UC01ApprovalOffer
	Consumed         bool
	Withheld         bool
	Reopened         *api.UC01RevisionBinding
	scenarioRecords  []bc.UC01ScenarioAgreementRecord
	scenarioUpdates  *bc.UC01ScenarioAgreementUpdates
}

// ReviewTransaction must compare and settle against the same project version.
type ReviewTransaction func(context.Context, api.AuthenticatedCaller, func(*CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error)

// ReviewTransactionFor adapts immutable owner snapshots and conditional writes.
// The version must cover reviewer, ledger, validation and decision state together.
func ReviewTransactionFor(load func(context.Context, api.AuthenticatedCaller) (CheckedReview, uint64, error),
	commit func(context.Context, api.AuthenticatedCaller, uint64, CheckedReview) error) ReviewTransaction {
	if load == nil || commit == nil {
		return nil
	}
	return func(ctx context.Context, caller api.AuthenticatedCaller, apply func(*CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error) {
		next, v, err := load(ctx, caller)
		if err != nil {
			return api.ReviewReceipt{}, err
		}
		receipt := apply(&next)
		if receipt.Outcome == api.UC01OutcomeAccepted || receipt.Outcome == api.UC01OutcomeQuestion || receipt.Outcome == api.UC01OutcomeRetry {
			if err := ctx.Err(); err != nil {
				return api.ReviewReceipt{}, err
			}
			if err := commit(ctx, caller, v, next); err != nil {
				return api.ReviewReceipt{}, err
			}
		}
		return receipt, nil
	}
}

func NewCheckedReviewHandler(tx ReviewTransaction) func(context.Context, api.AuthenticatedCaller, api.ReviewCommand) (api.ReviewReceipt, error) {
	return func(ctx context.Context, caller api.AuthenticatedCaller, cmd api.ReviewCommand) (api.ReviewReceipt, error) {
		if tx == nil || ctx == nil || caller.Role != api.CallerRoleEngineer || !identified(caller.PrincipalId, caller.ProjectId) {
			return unavailableReview("protected engineer review unavailable"), nil
		}
		if err := ctx.Err(); err != nil {
			return api.ReviewReceipt{}, err
		}
		receipt, err := tx(ctx, caller, func(s *CheckedReview) api.ReviewReceipt {
			if s == nil || s.Reviewer != caller || ctx.Err() != nil {
				return unavailableReview("review authority unavailable")
			}
			return s.reviewWithContext(ctx, cmd)
		})
		if err != nil {
			return api.ReviewReceipt{}, err
		}
		return receipt, nil
	}
}

func (s *CheckedReview) review(cmd api.ReviewCommand) api.ReviewReceipt {
	return s.reviewWithContext(context.Background(), cmd)
}
func (s *CheckedReview) reviewWithContext(ctx context.Context, cmd api.ReviewCommand) api.ReviewReceipt {
	rejected := api.ReviewReceipt{Outcome: api.UC01OutcomeRejected, Reason: "review is no longer current"}
	switch c := cmd.(type) {
	case api.ReopenApprovedStage:
		if s.AwaitingFeedback && (s.EarlierRevision == nil || *s.EarlierRevision != c.ApprovedRevision) {
			return rejected
		}
		if s.Reopened != nil || !s.currentApproval(c.ApprovedRevision) {
			return rejected
		}
		if s.hasScenarioScope(c.ApprovedRevision) {
			updates := s.scenarioReopeningUpdates(c.ApprovedRevision)
			if updates == nil {
				return rejected
			}
			s.scenarioUpdates = updates
			rejected.ScenarioOutcome = api.UC01ScenarioAgreementOutcomeRetired
		}
		s.AwaitingFeedback = false
		s.Reopened = &c.ApprovedRevision
		return api.ReviewReceipt{Outcome: api.UC01OutcomeAccepted, ScenarioOutcome: rejected.ScenarioOutcome}
	case api.ReadReviewOffer:
		offer := s.currentOffer()
		if offer == nil || c.StageName != offer.Draft.Revision.StageName {
			return unavailableReview("checked offer unavailable")
		}
		s.Presented = offer
		return api.ReviewReceipt{Outcome: api.UC01OutcomeQuestion, Reason: "awaiting an engineer response", Offer: copyOffer(*offer), ProposedScenario: s.scenarioTerms()}
	case api.DecideReviewOffer:
		if c.FinalConfirmation != nil {
			return rejected
		}
		if c.FeedbackKind != "" || c.EarlierOfferId != nil {
			return s.withFeedback(ctx, c)
		}
		if s.Consumed {
			rejected.ScenarioOutcome = s.scenarioDecision(ctx, c)
			return rejected
		}
		offer := s.currentOffer()
		if offer == nil || !reflect.DeepEqual(offer, s.Presented) || c.OfferId != offer.OfferId || c.DraftId != offer.Draft.DraftId {
			return rejected
		}
		if c.Choice != vote.UC01DecisionWithhold && c.Choice != vote.UC01DecisionApprove {
			return rejected
		}
		scenario := s.scenarioDecision(ctx, c)
		switch c.Choice {
		case vote.UC01DecisionWithhold:
			s.Consumed, s.Withheld = true, true
			return api.ReviewReceipt{Outcome: api.UC01OutcomeQuestion, Reason: "approval was withheld", ScenarioOutcome: scenario}
		case vote.UC01DecisionApprove:
			s.Consumed = true
			s.Ledger.Approved = append(slices.Clip(s.Ledger.Approved), bc.UC01ApprovedDraft{ReviewedOffer: *offer})
			s.Ledger.Revalidate = slices.DeleteFunc(slices.Clone(s.Ledger.Revalidate), func(stage string) bool { return stage == offer.Draft.Revision.StageName })
			return api.ReviewReceipt{Outcome: api.UC01OutcomeAccepted, ScenarioOutcome: scenario}
		}
	}
	return rejected
}

func copyOffer(o api.UC01ApprovalOffer) *api.UC01ApprovalOffer {
	data, err := json.Marshal(o)
	var copy api.UC01ApprovalOffer
	if err != nil || json.Unmarshal(data, &copy) != nil {
		return nil
	}
	return &copy
}

func identified(fields ...string) bool {
	for _, v := range fields {
		if strings.TrimSpace(v) == "" {
			return false
		}
	}
	return true
}

func (s *CheckedReview) currentApproval(r api.UC01RevisionBinding) bool {
	if !identified(r.StageName, r.RevisionKey, r.Fingerprint) || slices.Contains(s.Ledger.Revalidate, r.StageName) {
		return false
	}
	for _, a := range slices.Backward(s.Ledger.Approved) {
		if a.ReviewedOffer.Draft.Revision.StageName == r.StageName {
			return a.ReviewedOffer.Draft.Revision == r
		}
	}
	return false
}

func (s *CheckedReview) currentOffer() *api.UC01ApprovalOffer {
	v := s.Validation
	if s.Consumed || s.Withheld || s.Reopened != nil || !s.validAttempt() || !hasWorkingReviewDraft(&s.Ledger, v.Checked.StageName) {
		return nil
	}
	for _, a := range s.Ledger.Approved {
		if a.ReviewedOffer.OfferId == v.AttemptId {
			return nil
		}
	}
	for _, d := range s.Ledger.Working {
		if d.Revision == v.Checked && s.checkedDraft(d) {
			offer := copyOffer(api.UC01ApprovalOffer{OfferId: v.AttemptId, Draft: d})
			if s.Presented != nil && !reflect.DeepEqual(s.Presented, offer) {
				return nil
			}
			return offer
		}
	}
	return nil
}

func (s *CheckedReview) validAttempt() bool {
	v := s.Validation
	r := v.Checked
	return identified(v.AttemptId, r.StageName, r.RevisionKey, r.Fingerprint) &&
		slices.Contains(s.Ledger.AttemptIds, v.AttemptId) && v.Sequence > 0 && v.Sequence == s.Ledger.LastValidationSequence &&
		v.Disposition == bc.UC01ValidationStatePassed && v.Completed != nil && v.Completed.ChecksPassed &&
		v.Completed.Sequence == v.Sequence && v.Completed.DraftFingerprint == r.Fingerprint && slices.Contains(v.ChecksRun, bc.UC01CheckKindModelRules)
}

func (s *CheckedReview) checkedDraft(d api.UC01Draft) bool {
	if !identified(d.DraftId) || len(d.Slices) == 0 || !d.InputsObserved || !slices.Equal(d.Inputs, s.Validation.CheckedInputs) {
		return false
	}
	for _, r := range d.Inputs {
		if !s.currentApproval(r) {
			return false
		}
	}
	checks := s.Validation.ChecksRun
	for _, part := range d.Slices {
		if !identified(part.SliceId) {
			return false
		}
		if part.ModelPart == api.UC01ModelPartArchitectureAndInterfaces && (!slices.Contains(checks, bc.UC01CheckKindComponentCycles) || !slices.Contains(checks, bc.UC01CheckKindRequiredApis)) {
			return false
		}
	}
	return true
}
