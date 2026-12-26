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

func scenarioRetirementUpdates(scope bc.UC01ScenarioReviewScope, checked *bc.UC01CheckedScenarioOffer, cause bc.UC01ScenarioRetirementCause) *bc.UC01ScenarioAgreementUpdates {
	retirement := bc.UC01ScenarioAgreementRetirement{Previous: scope, Cause: cause}
	return &bc.UC01ScenarioAgreementUpdates{
		Changes:             modelvalue.Nonempty[bc.UC01ScenarioAgreementChange]{{Expected: &scope, RetireAgreement: &retirement}},
		CheckedOffers:       modelvalue.List[bc.UC01CheckedScenarioOffer]{*checked},
		RetirementWitnesses: modelvalue.List[bc.UC01ScenarioAgreementRetirement]{retirement},
	}
}

func validScenarioWitness(scope bc.UC01ScenarioReviewScope, checked *bc.UC01CheckedScenarioOffer) bool {
	return checked != nil && sameScenarioWireValue(checked.Scope, scope) && checked.Proposal.Reviewer == scope.Reviewer &&
		checked.Verified.Revision == scope.Offer.Draft.Revision && sameScenarioWireValue(checked.Proposal.Terms, checked.Verified.Terms)
}

func sameScenarioWireValue[T any](a, b T) bool {
	left, err := json.Marshal(a)
	if err != nil {
		return false
	}
	right, err := json.Marshal(b)
	return err == nil && string(left) == string(right)
}

func (s *CheckedReview) scenarioReopeningUpdates(revision api.UC01RevisionBinding) *bc.UC01ScenarioAgreementUpdates {
	if s.Reopened != nil || !s.currentApproval(revision) {
		return nil
	}
	var scenario *bc.UC01ScenarioAgreementRecord
	if s.Scenario != nil && s.Scenario.Review.Offer.Draft.Revision == revision {
		scenario = s.Scenario
	}
	for i := range s.scenarioRecords {
		candidate := &s.scenarioRecords[i]
		if candidate.Review.Offer.Draft.Revision == revision {
			if scenario != nil && !sameScenarioWireValue(scenario, candidate) {
				return nil
			}
			scenario = candidate
		}
	}
	if scenario == nil || scenario.RetiredBy != nil || scenario.Review.Reviewer != s.Reviewer || !validScenarioWitness(scenario.Review, scenario.CheckedOffer) {
		return nil
	}
	for _, approval := range slices.Backward(s.Ledger.Approved) {
		if approval.ReviewedOffer.Draft.Revision.StageName == revision.StageName {
			if approval.ReviewedOffer.Draft.Revision != revision || !sameScenarioWireValue(approval.ReviewedOffer, scenario.Review.Offer) {
				return nil
			}
			return scenarioRetirementUpdates(scenario.Review, scenario.CheckedOffer, bc.UC01ScenarioRetirementCauseReopened)
		}
	}
	return nil
}

func (s *CheckedReview) hasScenarioScope(revision api.UC01RevisionBinding) bool {
	if s.Scenario != nil && s.Scenario.Review.Offer.Draft.Revision == revision {
		return true
	}
	return slices.ContainsFunc(s.scenarioRecords, func(record bc.UC01ScenarioAgreementRecord) bool { return record.Review.Offer.Draft.Revision == revision })
}

func projectScenarioSupersession(scenario *bc.UC01ScenarioAgreementRecord, reviewer api.AuthenticatedCaller, before, after bc.UC01ReviewLedger, affected []string) *bc.UC01ScenarioAgreementUpdates {
	if scenario == nil || scenario.RetiredBy != nil || scenario.Review.Reviewer != reviewer || !validScenarioWitness(scenario.Review, scenario.CheckedOffer) || len(after.CommittedKeys) <= len(before.CommittedKeys) {
		return nil
	}
	scope := scenario.Review
	stage := scope.Offer.Draft.Revision.StageName
	previous := false
	for _, draft := range before.Working {
		if draft.Revision.StageName == stage {
			if draft.DraftId != scope.Offer.Draft.DraftId || draft.Revision != scope.Offer.Draft.Revision {
				return nil
			}
			previous = true
			break
		}
	}
	if !previous {
		return nil
	}
	retire := slices.Contains(affected, stage)
	for _, draft := range after.Working {
		if draft.Revision.StageName == stage && draft.Revision != scope.Offer.Draft.Revision {
			retire = true
			break
		}
	}
	if !retire {
		return nil
	}
	return scenarioRetirementUpdates(scope, scenario.CheckedOffer, bc.UC01ScenarioRetirementCauseSuperseded)
}

func projectScenarioSupersessions(records []bc.UC01ScenarioAgreementRecord, reviewer api.AuthenticatedCaller, before, after bc.UC01ReviewLedger, affected, order []string, prior *bc.UC01ScenarioAgreementUpdates) *bc.UC01ScenarioAgreementUpdates {
	updates := &bc.UC01ScenarioAgreementUpdates{}
	for _, stage := range order {
		for i := range records {
			record := &records[i]
			if record.Review.Offer.Draft.Revision.StageName != stage || hasScenarioRetirement(prior, record.Review) {
				continue
			}
			projected := projectScenarioSupersession(record, reviewer, before, after, affected)
			if projected == nil {
				continue
			}
			updates.Changes = append(updates.Changes, projected.Changes[0])
			updates.CheckedOffers = append(updates.CheckedOffers, projected.CheckedOffers[0])
			updates.RetirementWitnesses = append(updates.RetirementWitnesses, projected.RetirementWitnesses[0])
		}
	}
	if len(updates.Changes) == 0 {
		return nil
	}
	return updates
}

func hasScenarioRetirement(updates *bc.UC01ScenarioAgreementUpdates, scope bc.UC01ScenarioReviewScope) bool {
	if updates == nil {
		return false
	}
	for _, notice := range updates.RetirementWitnesses {
		if sameScenarioWireValue(notice.Previous, scope) {
			return true
		}
	}
	return false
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
