package designcontrol

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type registeredReviewState struct {
	CheckedReview
	ScenarioUpdates *bc.UC01ScenarioAgreementUpdates `json:"scenarioUpdates,omitempty"`
	ScenarioRecords []bc.UC01ScenarioAgreementRecord `json:"scenarioRecords,omitempty"`
}

// RegisteredReviewTransaction keeps presentation and decision in the owner.
// Only a trusted validation handoff supplies the registered attempt.
func RegisteredReviewTransaction(reg bc.UC01DraftValidationRegistration, validation bc.UC01ValidationAttempt,
	settle func(context.Context, api.AuthenticatedCaller, bc.UC01DraftValidationRegistration, func(*bc.UC01ReviewLedger, []byte, []string) ([]byte, error)) error) ReviewTransaction {
	if settle == nil || reg.Validation.AttemptId != validation.AttemptId || reg.Validation.Sequence != validation.Sequence || reg.Source.Revision != validation.Checked {
		return nil
	}
	raw, err := json.Marshal(validation)
	if err != nil {
		return nil
	}
	return func(ctx context.Context, caller api.AuthenticatedCaller, apply func(*CheckedReview) api.ReviewReceipt) (api.ReviewReceipt, error) {
		var receipt api.ReviewReceipt
		var scenarioUpdates *bc.UC01ScenarioAgreementUpdates
		err := settle(ctx, caller, reg, func(l *bc.UC01ReviewLedger, prior []byte, order []string) ([]byte, error) {
			state := CheckedReview{Reviewer: caller}
			if err := json.Unmarshal(raw, &state.Validation); err != nil {
				return nil, err
			}
			if prior != nil {
				var old registeredReviewState
				if json.Unmarshal(prior, &old) != nil {
					return nil, errors.New("managed review changed")
				}
				if reflect.DeepEqual(old.CheckedReview, CheckedReview{}) {
					state.scenarioRecords = old.ScenarioRecords
				} else if old.Reviewer != caller || !reflect.DeepEqual(old.Validation, state.Validation) {
					return nil, errors.New("managed review changed")
				} else {
					state = old.CheckedReview
					scenarioUpdates = old.ScenarioUpdates
					state.scenarioRecords = old.ScenarioRecords
				}
			}
			state.order = order
			state.Ledger = *l
			receipt = apply(&state)
			if receipt.Outcome != api.UC01OutcomeAccepted && receipt.Outcome != api.UC01OutcomeQuestion && receipt.Outcome != api.UC01OutcomeRetry {
				return nil, nil
			}
			if state.scenarioUpdates != nil {
				scenarioUpdates = state.scenarioUpdates
			}
			*l = state.Ledger
			state.Ledger = bc.UC01ReviewLedger{}
			state.scenarioRecords = nil
			return json.Marshal(registeredReviewState{CheckedReview: state, ScenarioUpdates: scenarioUpdates})
		})
		if err != nil {
			return api.ReviewReceipt{}, err
		}
		return receipt, nil
	}
}
