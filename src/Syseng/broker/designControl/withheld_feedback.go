package designcontrol

import (
	"context"
	"slices"

	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// The current registration supplies the accepted order. The caller can
// identify an earlier offer, but cannot provide its revision or reopen it.
func (s *CheckedReview) withFeedback(ctx context.Context, c api.DecideReviewOffer) api.ReviewReceipt {
	reject := api.ReviewReceipt{Outcome: api.UC01OutcomeRejected, Reason: "feedback requires the current withheld offer"}
	if c.Choice != owner.UC01DecisionWithhold || c.ScenarioDecision != nil || s.Presented == nil || s.Reopened != nil || s.Consumed && !s.AwaitingFeedback {
		return reject
	}
	next := *s
	next.Consumed, next.Withheld = false, false
	offer := next.currentOffer()
	if offer == nil || offer.OfferId != c.OfferId || offer.Draft.DraftId != c.DraftId {
		return reject
	}
	feedback := owner.UC01ReviewFeedback{OfferId: c.OfferId, Kind: c.FeedbackKind}
	switch c.FeedbackKind {
	case owner.UC01FeedbackKindClearCorrection, owner.UC01FeedbackKindUnresolvedDecision:
		if c.EarlierOfferId != nil {
			return reject
		}
	case owner.UC01FeedbackKindAffectsEarlierApproval:
		if c.EarlierOfferId == nil || !identified(*c.EarlierOfferId) || !slices.Contains(s.order, offer.Draft.Revision.StageName) {
			return reject
		}
		feedback.EarlierOfferId = *c.EarlierOfferId
	default:
		return reject
	}
	next.Consumed, next.Withheld = true, true
	result, err := next.ResolveFeedback(ctx, s.order, feedback)
	if err != nil || ctx.Err() != nil {
		return reject
	}
	next.AwaitingFeedback = result.Outcome != api.UC01OutcomeRetry
	next.EarlierRevision = nil
	reply := api.ReviewReceipt{Outcome: result.Outcome, Reason: result.Reason}
	if c.FeedbackKind == owner.UC01FeedbackKindAffectsEarlierApproval {
		if result.EarlierApproval == nil {
			return reject
		}
		rev := result.EarlierApproval.ReviewedOffer.Draft.Revision
		if !s.currentApproval(rev) {
			return reject
		}
		next.EarlierRevision = &rev
		response := rev
		reply.EarlierRevision = &response
	}
	*s = next
	return reply
}
