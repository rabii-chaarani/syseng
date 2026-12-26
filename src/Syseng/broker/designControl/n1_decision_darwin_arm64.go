//go:build syseng_codebasegraph && cgo

package designcontrol

import (
	"encoding/json"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ValidateN1Decision checks the original consumed presentation without
// calling the command handler or creating a new approval offer.
func ValidateN1Decision(raw []byte, reviewer api.AuthenticatedCaller, registration bc.UC01DraftValidationRegistrationReceipt) (withheld, verified bool) {
	var state registeredReviewState
	if json.Unmarshal(raw, &state) != nil || !state.Consumed || state.Reviewer != reviewer || reviewer.Role != api.CallerRoleEngineer ||
		state.Presented == nil || state.AwaitingFeedback || state.Reopened != nil || state.EarlierRevision != nil || state.Scenario != nil {
		return false, false
	}
	r := registration.Registration
	if registration.RegisteredLedger == nil || registration.Disposition != bc.UC01DraftRegistrationDispositionRegistered || r.Source.Revision.StageName != "Needs" ||
		state.Validation.Checked != r.Source.Revision || state.Validation.Sequence != r.Validation.Sequence || state.Validation.AttemptId != r.Validation.AttemptId || state.Presented.OfferId != r.Validation.AttemptId {
		return false, false
	}
	state.Ledger = *registration.RegisteredLedger
	if len(state.Ledger.Approved) != 0 || len(state.Ledger.Working) != 1 || !state.validAttempt() {
		return false, false
	}
	draft := state.Ledger.Working[0]
	// Records uses gob and the presentation uses JSON. Compare the modeled
	// bytes so an empty list and its decoded zero value agree.
	if !sameScenarioWireValue(draft, state.Presented.Draft) || draft.Revision != state.Validation.Checked || !state.checkedDraft(draft) {
		return false, false
	}
	return state.Withheld, true
}
