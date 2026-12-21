package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CheckedReviewRecords binds trusted startup evidence to a single registered
// validation. No reviewer or validation data comes from the command.
func CheckedReviewRecords(store *records.PolicyStore, reviewer api.AuthenticatedCaller, validation bc.UC01ValidationAttempt) dc.ReviewTransaction {
	registered, encodeErr := json.Marshal(validation)
	if store == nil || encodeErr != nil {
		return nil
	}
	return func(ctx context.Context, caller api.AuthenticatedCaller, apply func(*dc.CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error) {
		if reviewer != caller {
			return api.ReviewReceipt{}, errors.New("wrong review authority")
		}
		var receipt api.ReviewReceipt
		err := store.SettleOrdinaryReview(ctx, caller, validation.AttemptId, func(ledger *bc.UC01ReviewLedger, previous []byte) ([]byte, error) {
			state := dc.CheckedReview{Reviewer: reviewer}
			if previous == nil {
				if err := json.Unmarshal(registered, &state.Validation); err != nil {
					return nil, err
				}
			} else {
				if err := json.Unmarshal(previous, &state); err != nil {
					return nil, err
				}
				saved, err := json.Marshal(state.Validation)
				if err != nil || state.Reviewer != caller || !bytes.Equal(saved, registered) {
					receipt = api.ReviewReceipt{Outcome: api.UC01OutcomeRejected, Reason: "review registration changed"}
					return nil, nil
				}
			}
			state.Ledger = *ledger
			receipt = apply(&state)
			if receipt.Outcome != api.UC01OutcomeAccepted && receipt.Outcome != api.UC01OutcomeQuestion && receipt.Outcome != api.UC01OutcomeRetry {
				return nil, nil
			}
			*ledger = state.Ledger
			state.Ledger = bc.UC01ReviewLedger{}
			return json.Marshal(state)
		})
		if err != nil {
			return api.ReviewReceipt{}, err
		}
		return receipt, nil
	}
}
