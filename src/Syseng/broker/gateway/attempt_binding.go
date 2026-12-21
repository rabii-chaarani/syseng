package gateway

import (
	"strings"
	"unicode/utf8"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func completeBinding(fields ...string) bool {
	for _, field := range fields {
		if strings.TrimSpace(field) == "" || !utf8.ValidString(field) {
			return false
		}
	}
	return true
}

func matchesAttemptPolicy(policy bc.StoredAttemptPolicy, attempt contracts.AgentAttempt) bool {
	return policy.ProjectId == attempt.Caller.ProjectId && policy.AttemptId == attempt.AttemptId &&
		policy.Operation == attempt.Operation && completeBinding(policy.PolicyRevision, policy.Workflow, policy.Step, policy.RequiredTool, policy.RequiredStep)
}

func sameAttempt(a, b contracts.AgentAttempt) bool {
	return a.Caller == b.Caller && a.AttemptId == b.AttemptId && a.ProfileId == b.ProfileId &&
		a.Operation == b.Operation && a.ActualRoute == b.ActualRoute && a.RequestFingerprint != nil &&
		b.RequestFingerprint != nil && *a.RequestFingerprint == *b.RequestFingerprint
}

func (gateway *OperationGateway) matchesObservedAttempt(dispatch contracts.AgentDispatch, observed contracts.AgentAttempt) bool {
	if gateway.BindAgentCall == nil || !validAgentCall(dispatch.Request) || observed.Caller.Role != contracts.CallerRoleAgent ||
		!sameAttempt(dispatch.Attempt, observed) || !completeBinding(observed.Caller.ProjectId, observed.Caller.PrincipalId, observed.AttemptId,
		observed.ProfileId, observed.Operation, observed.ActualRoute, *observed.RequestFingerprint) {
		return false
	}
	operation, fingerprint, err := gateway.BindAgentCall(dispatch.Request)
	return err == nil && operation == observed.Operation && fingerprint == *observed.RequestFingerprint
}
