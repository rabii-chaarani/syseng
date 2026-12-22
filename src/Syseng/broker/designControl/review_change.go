package designcontrol

import (
	"context"
	"errors"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func runReviewAction(ctx context.Context, name string, inputs map[string]any) (modelvalue.Slots, error) {
	p, err := behaviorProgram()
	if err != nil {
		return nil, err
	}
	slots := modelvalue.Slots{}
	for key, value := range inputs {
		slots[key], err = modelvalue.FromGo(value)
		if err != nil {
			return nil, err
		}
	}
	r, err := p.Run(ctx, name, slots, nil)
	return r.Slots, err
}

// ResolveFeedback identifies the next decision. Reopening still requires an
// authenticated ReopenApprovedStage through the protected review transaction.
func (s CheckedReview) ResolveFeedback(ctx context.Context, order []string, feedback owner.UC01ReviewFeedback) (owner.UC01FeedbackResolution, error) {
	if !s.Withheld || !s.Consumed || s.Presented == nil || feedback.OfferId != s.Presented.OfferId || s.Reopened != nil {
		return owner.UC01FeedbackResolution{}, errors.New("feedback requires the current withheld offer")
	}
	feedback.Reopening = nil
	review := owner.UC01StageReview{Withheld: true, Offered: s.Presented, Current: s.Ledger, Outcome: api.UC01OutcomeQuestion}
	result, err := runReviewAction(ctx, "SysengUC01Feedback::RespondToWithheldApproval", map[string]any{"withheldReview": review, "feedback": feedback, "order": order})
	if err != nil {
		return owner.UC01FeedbackResolution{}, err
	}
	return modelvalue.ToGo[owner.UC01FeedbackResolution](result["feedbackResult"], nil)
}

// ReassessCommit is applied inside the owner's transaction after a confirmed
// correction. No old presentation or validation survives the new revision.
func (s *CheckedReview) ReassessCommit(ctx context.Context, order []string, committed api.UC01Draft) ([]string, error) {
	r := committed.Revision
	if s.AwaitingFeedback || !identified(r.StageName, r.RevisionKey, r.Fingerprint, committed.DraftId) || len(committed.Slices) == 0 || !committed.InputsObserved || slices.Contains(s.Ledger.CommittedKeys, r.RevisionKey) || !slices.Contains(order, r.StageName) {
		return nil, errors.New("expected a fresh committed draft")
	}
	for _, draft := range s.Ledger.Working {
		if !slices.Contains(order, draft.Revision.StageName) {
			return nil, errors.New("incomplete review order")
		}
	}
	before, reviewer := s.Ledger, s.Reviewer
	scenarios, previousUpdates := slices.Clone(s.scenarioRecords), s.scenarioUpdates
	if s.Scenario != nil && !slices.ContainsFunc(scenarios, func(record bc.UC01ScenarioAgreementRecord) bool { return sameScenarioWireValue(record.Review, s.Scenario.Review) }) {
		scenarios = append(scenarios, *s.Scenario)
	}
	inputs := map[string]any{"previousLedger": s.Ledger, "committedDraft": committed, "selectedOrder": order}
	if s.Reopened != nil {
		if r.StageName != s.Reopened.StageName || !s.currentApproval(*s.Reopened) {
			return nil, errors.New("stale reopening")
		}
		for _, approval := range s.Ledger.Approved {
			if approval.ReviewedOffer.Draft.Revision == *s.Reopened {
				inputs["reopened"] = approval
			}
		}
	} else if !s.Withheld || s.Presented == nil || s.Presented.Draft.Revision.StageName != r.StageName {
		return nil, errors.New("no current correction requested")
	}
	result, err := runReviewAction(ctx, "SysengUC01Reassessment::ReassessDependentDrafts", inputs)
	if err != nil {
		return nil, err
	}
	ledger, err := modelvalue.ToGo[bc.UC01ReviewLedger](result["updatedLedger"], nil)
	if err != nil {
		return nil, err
	}
	affected, err := modelvalue.ToGo[[]string](result["affectedStages"], nil)
	if err != nil {
		return nil, err
	}
	updates := projectScenarioSupersessions(scenarios, reviewer, before, ledger, affected, order, previousUpdates)
	*s = CheckedReview{Reviewer: reviewer, Ledger: ledger, scenarioUpdates: updates}
	return affected, nil
}
