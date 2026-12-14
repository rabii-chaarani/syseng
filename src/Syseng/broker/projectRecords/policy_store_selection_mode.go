package projectRecords

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func usesLiveAttemptPolicy(store *PolicyStore, selection *brokercontracts.RecordSelection) bool {
	if store == nil || selection == nil || selection.Attempt == nil {
		return false
	}
	if selection.PlanningRead != nil || selection.PlanningSaveRead != nil || !validCaller(selection.Caller) {
		return false
	}
	attempt := selection.Attempt
	return sameCaller(attempt.Caller, selection.Caller) && attempt.AttemptId != "" && attempt.Operation != ""
}
