package projectRecords

import (
	"errors"
	"strings"

	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validCurrentPolicyCaller(caller sysengcontracts.AuthenticatedCaller) bool {
	return validCaller(caller) && caller.Role == sysengcontracts.CallerRoleAgent
}

func validateCurrentAttemptPolicyConfig(policy CurrentAttemptPolicyConfig) error {
	if !validCurrentPolicyCaller(policy.Caller) {
		return errors.New("current attempt policy configuration is invalid")
	}
	for _, value := range []string{policy.Operation, policy.PolicyRevision, policy.Workflow, policy.Step, policy.RequiredTool, policy.RequiredStep} {
		if !canonicalPolicyValue(value) {
			return errors.New("current attempt policy configuration is invalid")
		}
	}
	return nil
}

func canonicalPolicyValue(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}
