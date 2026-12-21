package designcontrol

import (
	"bytes"
	"context"
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validFinalDecision(c api.DecideReviewOffer) bool {
	if c.FeedbackKind != "" || c.EarlierOfferId != nil || c.ScenarioDecision != nil || !identified(c.DraftId, c.OfferId) {
		return false
	}
	f := c.FinalConfirmation
	if c.Choice == owner.UC01DecisionWithhold {
		return f == nil
	}
	return c.Choice == owner.UC01DecisionApprove && f != nil && f.ArchitectureReviewed && f.ExpectedBehaviourConfirmed && f.SimplicityConfirmed
}

func prepareFinal(ctx context.Context, h designwork.Head, caller api.AuthenticatedCaller, p FinalProviders) (finalPresentation, error) {
	var empty finalPresentation
	if p.Inspect == nil || p.Observe == nil || p.Run == nil {
		return empty, errDesignUnavailable
	}
	plan, err := p.Inspect(ctx, h.Sources)
	if err != nil {
		return empty, err
	}
	result, err := CompleteDesign(ctx, h.Read.Schedule.EffectiveOrder, h.Ledger, plan, p.Run, nil)
	if err != nil {
		return empty, err
	}
	if result.Offered == nil || !identified(result.Offered.ApprovalOffer.OfferId, result.Offered.ApprovalOffer.Draft.DraftId) {
		return empty, errDesignUnavailable
	}
	return finalPresentation{Reviewer: caller, Version: h.Version, Offer: *result.Offered}, nil
}

// Reevaluate current evidence under the Records guard. Reading an offer
// or settling it must never run the scheduled simulation again.
func (s finalPresentation) recheck(ctx context.Context, h designwork.Head, p FinalProviders, reply *owner.UC01FinalReply) (owner.UC01FinalResult, bool) {
	if p.Inspect == nil || p.Observe == nil {
		return owner.UC01FinalResult{}, false
	}
	plan, err := p.Inspect(ctx, h.Sources)
	if err != nil {
		return owner.UC01FinalResult{}, false
	}
	var confirm func(context.Context, owner.UC01FinalOffer) (owner.UC01FinalReply, error)
	if reply != nil {
		confirm = func(_ context.Context, o owner.UC01FinalOffer) (owner.UC01FinalReply, error) {
			if !sameFinalOffer(&o, &s.Offer) {
				return owner.UC01FinalReply{}, errDesignUnavailable
			}
			return *reply, nil
		}
	}
	result, err := CompleteDesign(ctx, h.Read.Schedule.EffectiveOrder, h.Ledger, plan, p.Observe, confirm)
	return result, err == nil && ctx.Err() == nil && sameFinalOffer(result.Offered, &s.Offer)
}

func (s *finalPresentation) settle(ctx context.Context, h designwork.Head, p FinalProviders, c api.DecideReviewOffer) bool {
	reply := owner.UC01FinalReply{Response: owner.UC01ApprovalReply{Responder: bc.UC01ActorEngineer, Choice: c.Choice, OfferId: c.OfferId, DraftId: c.DraftId}}
	if f := c.FinalConfirmation; f != nil {
		reply.ArchitectureReviewed = f.ArchitectureReviewed
		reply.ExpectedBehaviourConfirmed = f.ExpectedBehaviourConfirmed
		reply.SimplicityConfirmed = f.SimplicityConfirmed
	}
	result, ok := s.recheck(ctx, h, p, &reply)
	if !ok {
		return false
	}
	s.Withheld = c.Choice == owner.UC01DecisionWithhold
	if s.Withheld {
		s.Receipt = api.ReviewReceipt{Outcome: api.UC01OutcomeQuestion, Reason: "final approval was withheld"}
	} else if result.Outcome == api.UC01OutcomeComplete {
		s.Receipt = api.ReviewReceipt{Outcome: api.UC01OutcomeComplete, Reason: "final review completed"}
	} else {
		return false
	}
	s.Decision = &c
	return true
}

// Model lists serialize nil and empty as the same JSON array. Use the
// protected wire representation for both the live and stored presentations.
func sameFinalOffer(a, b *owner.UC01FinalOffer) bool {
	if a == nil || b == nil {
		return false
	}
	left, err := json.Marshal(a)
	if err != nil {
		return false
	}
	right, err := json.Marshal(b)
	return err == nil && bytes.Equal(left, right)
}
