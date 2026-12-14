package projectRecords

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func decodeCurrentAttemptPolicy(payload []byte, caller sysengcontracts.AuthenticatedCaller, operation string) (*brokercontracts.StoredAttemptPolicy, bool) {
	policy, err := decode[brokercontracts.StoredAttemptPolicy](payload)
	if err != nil || policy.ProjectId != caller.ProjectId || policy.AttemptId != "" || policy.Operation != operation {
		return nil, false
	}
	for _, value := range []string{policy.PolicyRevision, policy.Workflow, policy.Step, policy.RequiredTool, policy.RequiredStep} {
		if !canonicalPolicyValue(value) {
			return nil, false
		}
	}
	return &policy, true
}
