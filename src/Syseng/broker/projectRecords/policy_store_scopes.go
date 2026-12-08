package projectRecords

import "fmt"

func approvedPolicyScopes(policies []CurrentAttemptPolicyConfig) (map[attemptPolicyScope]struct{}, error) {
	authorized := make(map[attemptPolicyScope]struct{}, len(policies))
	for _, policy := range policies {
		if err := validateCurrentAttemptPolicyConfig(policy); err != nil {
			return nil, err
		}
		scope := currentPolicyScope(policy.Caller, policy.Operation)
		if _, duplicate := authorized[scope]; duplicate {
			return nil, fmt.Errorf("duplicate current attempt policy for %s", policy.Operation)
		}
		authorized[scope] = struct{}{}
	}
	return authorized, nil
}
