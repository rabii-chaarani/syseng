package projectRecords

import sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"

func currentPolicyScope(caller sysengcontracts.AuthenticatedCaller, operation string) attemptPolicyScope {
	return attemptPolicyScope{caller.ProjectId, caller.PrincipalId, string(caller.Role), operation}
}

func (store *PolicyStore) authorizedAttempt(attempt sysengcontracts.AgentAttempt) bool {
	if !validCurrentPolicyCaller(attempt.Caller) || attempt.AttemptId == "" || !canonicalPolicyValue(attempt.Operation) {
		return false
	}
	_, authorized := store.authorized[currentPolicyScope(attempt.Caller, attempt.Operation)]
	return authorized
}
