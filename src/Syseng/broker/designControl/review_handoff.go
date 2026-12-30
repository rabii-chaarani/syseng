package designcontrol

import (
	"context"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CheckReviewHandoff checks the registration under the Records lock without
// recording a presentation on behalf of an engineer.
func CheckReviewHandoff(ctx context.Context, tx ReviewTransaction, reviewer api.AuthenticatedCaller, expected api.UC01ApprovalOffer) bool {
	current := false
	if tx == nil || reviewer.Role != api.CallerRoleEngineer {
		return false
	}
	_, err := tx(ctx, reviewer, func(s *CheckedReview) api.ReviewReceipt {
		current = s != nil && s.Reviewer == reviewer && s.Presented == nil && sameScenarioWireValue(s.currentOffer(), &expected)
		return api.ReviewReceipt{Outcome: api.UC01OutcomeRejected}
	})
	return err == nil && current && ctx.Err() == nil
}
