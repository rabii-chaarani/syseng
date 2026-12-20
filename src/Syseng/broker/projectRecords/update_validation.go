package projectRecords

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func validateProjectRecordUpdate(update *brokercontracts.ProjectRecordUpdate) *brokercontracts.StoreReceipt {
	if invalidFirstUpdate(update) {
		return blockedReceipt(invalidCallerBlocker)
	}
	if hasUnsupportedUpdateMode(update) {
		return blockedReceipt(invalidUpdateBlocker)
	}
	return nil
}

func hasUnsupportedUpdateMode(update *brokercontracts.ProjectRecordUpdate) bool {
	return update.DraftValidationRegistration != nil || update.DraftWrite != nil ||
		update.DraftRuleAuthority != nil || update.WorkingDraftSourceCommit != nil || update.ScenarioUpdates != nil
}
