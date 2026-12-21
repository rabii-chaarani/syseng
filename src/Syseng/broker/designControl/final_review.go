package designcontrol

import (
	"context"
	"encoding/json"
	"reflect"

	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// FinalReviewStore binds the review to the enrolled engineer, current
// assembly and one project-scoped transaction per command.
type FinalReviewStore interface {
	FinalReview(context.Context, api.AuthenticatedCaller, string, func(designwork.Head, []byte) ([]byte, string, bool, error)) error
}

type finalPresentation struct {
	Reviewer api.AuthenticatedCaller `json:"reviewer"`
	Version  string                  `json:"version"`
	Offer    owner.UC01FinalOffer    `json:"offer"`
	Decision *api.DecideReviewOffer  `json:"decision,omitempty"`
	Withheld bool                    `json:"withheld"`
	Receipt  api.ReviewReceipt       `json:"receipt"`
}

// NewFinalReviewHandler runs on the protected review lane. The stored
// schedule selects the final stage. No ordinary vote fallback is possible.
func NewFinalReviewHandler(store FinalReviewStore, p FinalProviders) func(context.Context, api.AuthenticatedCaller, api.ReviewCommand) (api.ReviewReceipt, error) {
	return func(ctx context.Context, caller api.AuthenticatedCaller, cmd api.ReviewCommand) (api.ReviewReceipt, error) {
		reject := api.ReviewReceipt{Outcome: api.UC01OutcomeRejected, Reason: "final review is unavailable or no longer current"}
		if ctx == nil || store == nil || caller.Role != api.CallerRoleEngineer || !identified(caller.ProjectId, caller.PrincipalId) {
			return reject, nil
		}
		if err := ctx.Err(); err != nil {
			return api.ReviewReceipt{}, err
		}
		var id string
		switch c := cmd.(type) {
		case api.ReadReviewOffer:
			if !identified(c.StageName) {
				return reject, nil
			}
		case api.DecideReviewOffer:
			if !validFinalDecision(c) {
				return reject, nil
			}
			id = c.OfferId
		default:
			return reject, nil
		}
		receipt := reject
		err := store.FinalReview(ctx, caller, id, func(h designwork.Head, previous []byte) ([]byte, string, bool, error) {
			var saved finalPresentation
			if len(previous) != 0 {
				if err := json.Unmarshal(previous, &saved); err != nil || saved.Reviewer != caller {
					return nil, "", false, errDesignUnavailable
				}
			}
			if saved.Decision != nil && id != "" {
				if reflect.DeepEqual(*saved.Decision, cmd) {
					receipt = saved.Receipt
				}
				return nil, "", false, nil
			}
			if h.Read.Schedule == nil || h.Version == "" || len(h.Read.Schedule.PendingStages) != 0 {
				return nil, "", false, nil
			}
			if read, ok := cmd.(api.ReadReviewOffer); ok {
				if read.StageName != h.Read.Schedule.FinalStage {
					return nil, "", false, nil
				}
				if saved.Decision != nil && !saved.Withheld {
					receipt = saved.Receipt
					return nil, "", false, nil
				}
				if len(previous) == 0 || saved.Withheld {
					state, err := prepareFinal(ctx, h, caller, p)
					if err != nil {
						return nil, "", false, err
					}
					receipt = state.present()
					return state.encode()
				}
			}
			if len(previous) == 0 || saved.Version != h.Version {
				return nil, "", false, nil
			}
			if id == "" {
				if _, ok := saved.recheck(ctx, h, p, nil); ok {
					receipt = saved.present()
				}
				return nil, "", false, nil
			}
			decision := cmd.(api.DecideReviewOffer)
			offer := saved.Offer.ApprovalOffer
			if decision.OfferId != offer.OfferId || decision.DraftId != offer.Draft.DraftId {
				return nil, "", false, nil
			}
			if !saved.settle(ctx, h, p, decision) {
				return nil, "", false, nil
			}
			receipt = saved.Receipt
			return saved.encode()
		})
		if err != nil {
			return api.ReviewReceipt{}, err
		}
		return receipt, nil
	}
}

func (s finalPresentation) present() api.ReviewReceipt {
	return api.ReviewReceipt{Outcome: api.UC01OutcomeQuestion, Reason: "review the final assembly and evidence", FinalOffer: &s.Offer}
}

func (s finalPresentation) encode() ([]byte, string, bool, error) {
	data, err := json.Marshal(s)
	return data, s.Offer.ApprovalOffer.OfferId, s.Decision != nil, err
}
