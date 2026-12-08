package designcontrol

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ReadProtectedReview hydrates the working stage without evaluating or issuing an offer.
func ReadProtectedReview(ctx context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand,
	read func(context.Context, contracts.AuthenticatedCaller) (*brokercontracts.UC01ReviewLedger, error)) (contracts.ReviewReceipt, error) {
	request, ok := command.(contracts.ReadReviewOffer)
	if !ok {
		return unavailableReview("this review route reads offers"), nil
	}
	if read == nil {
		return contracts.ReviewReceipt{}, errors.New("review design reader is unavailable")
	}
	design, err := read(ctx, caller)
	if err != nil {
		return contracts.ReviewReceipt{}, err
	}
	if !hasWorkingReviewDraft(design, request.StageName) {
		return unavailableReview("working draft is unavailable for the requested stage"), nil
	}
	return unavailableReview("checked offer is unavailable for the working draft"), nil
}

func unavailableReview(reason string) contracts.ReviewReceipt {
	return contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeUnavailable, Reason: reason}
}
