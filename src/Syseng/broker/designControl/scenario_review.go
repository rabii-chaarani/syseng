package designcontrol

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// WithScenarioOffer attaches an independent checked preflight only on a
// protected offer read. A decision can never supply its own proposal.
func WithScenarioOffer(tx ReviewTransaction, checked bc.UC01CheckedScenarioOffer) ReviewTransaction {
	if tx == nil {
		return nil
	}
	raw, err := json.Marshal(checked)
	if err != nil {
		return tx
	}
	return func(ctx context.Context, caller api.AuthenticatedCaller, apply func(*CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error) {
		return tx(ctx, caller, func(state *CheckedReview) api.ReviewReceipt {
			receipt := apply(state)
			if receipt.Offer == nil || state.Scenario != nil {
				return receipt
			}
			var witness bc.UC01CheckedScenarioOffer
			if json.Unmarshal(raw, &witness) != nil || !state.matchesScenario(&witness) {
				return receipt
			}
			state.Scenario = &bc.UC01ScenarioAgreementRecord{Review: witness.Scope, CheckedOffer: &witness}
			receipt.ProposedScenario = state.scenarioTerms()
			return receipt
		})
	}
}

func (s *CheckedReview) matchesScenario(w *bc.UC01CheckedScenarioOffer) bool {
	if w == nil || s.Presented == nil || w.ValidationSequence != s.Validation.Sequence || w.Scope.Reviewer != s.Reviewer || w.Proposal.Reviewer != s.Reviewer || s.Reviewer.Role != api.CallerRoleEngineer || !reflect.DeepEqual(w.Scope.Offer, *s.Presented) {
		return false
	}
	v := w.Verified
	t := v.Terms
	return v.Revision == s.Presented.Draft.Revision && slices.Equal(v.CheckedInputs, s.Presented.Draft.Inputs) && w.Proposal.Terms == t && t.Base.Scope.ProjectId == s.Reviewer.ProjectId && identified(t.Base.Scope.SnapshotId, t.Base.ModelEntry, t.OverlaySnapshotId, t.ClosureFingerprint, t.Request.ScenarioName, t.BoundInputs, t.ExpectedBehaviour)
}

func (s *CheckedReview) scenarioTerms() *api.UC01ProtectedScenarioTerms {
	if s.Scenario == nil || s.Scenario.RetiredBy != nil || s.Reopened != nil || !s.matchesScenario(s.Scenario.CheckedOffer) {
		return nil
	}
	v := s.Scenario.CheckedOffer.Verified
	t := v.Terms
	return &api.UC01ProtectedScenarioTerms{Revision: v.Revision, Scenario: t.Request, BaseSnapshotId: t.Base.Scope.SnapshotId, ModelEntry: t.Base.ModelEntry, OverlaySnapshotId: t.OverlaySnapshotId, ClosureFingerprint: t.ClosureFingerprint, BoundInputs: t.BoundInputs, ExpectedBehaviour: t.ExpectedBehaviour}
}

func (s *CheckedReview) scenarioDecision(ctx context.Context, c api.DecideReviewOffer) api.UC01ScenarioAgreementOutcome {
	d := c.ScenarioDecision
	if d == nil {
		return ""
	}
	presented := s.scenarioTerms()
	if presented == nil || !d.Agreed || d.ReviewedTerms != *presented || c.OfferId != s.Presented.OfferId || c.DraftId != s.Presented.Draft.DraftId {
		return api.UC01ScenarioAgreementOutcomeUnavailable
	}
	if s.Consumed {
		if s.Scenario.Accepted != nil && ((s.Withheld && c.Choice == owner.UC01DecisionWithhold) || (!s.Withheld && c.Choice == owner.UC01DecisionApprove)) {
			return api.UC01ScenarioAgreementOutcomeDuplicate
		}
		return api.UC01ScenarioAgreementOutcomeUnavailable
	}
	witness := s.Scenario.CheckedOffer
	confirmation := owner.UC01EarlyScenarioConfirmation{Caller: s.Reviewer, ExplicitlyAgreed: &d.Agreed, OfferId: c.OfferId, DraftId: c.DraftId, Revision: presented.Revision, Terms: witness.Verified.Terms}
	evidence := owner.UC01EarlyScenarioReview{Proposal: &witness.Proposal, Verified: &witness.Verified, Confirmation: &confirmation}
	result, err := runReviewAction(ctx, "SysengUC01ScenarioAgreement::CaptureEarlyScenarioAgreement", map[string]any{"offer": *s.Presented, "proposal": witness.Proposal, "evidence": evidence})
	if err != nil {
		return api.UC01ScenarioAgreementOutcomeUnavailable
	}
	accepted, err := modelvalue.ToGo[bc.UC01AcceptedEarlyScenario](result["agreement"], nil)
	if err != nil || accepted.ReviewedOffer.OfferId != c.OfferId {
		return api.UC01ScenarioAgreementOutcomeUnavailable
	}
	s.Scenario.Accepted = &accepted
	return api.UC01ScenarioAgreementOutcomeRecorded
}
