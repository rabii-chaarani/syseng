package gateway

import (
	"context"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) admitSourceConditions(ctx context.Context, observed contracts.AgentAttempt, dispatch contracts.AgentDispatch) (gatewaycontracts.AttemptConditions, string, error) {
	switch dispatch.Request.(type) {
	case contracts.GenerateSource, *contracts.GenerateSource:
	default:
		return observedConditions(observed), "", nil
	}
	if err := gateway.acquireAdmission(ctx); err != nil {
		return gatewaycontracts.AttemptConditions{}, "", err
	}
	defer gateway.releaseAdmission()
	if err := ctx.Err(); err != nil {
		return gatewaycontracts.AttemptConditions{}, "", err
	}
	return gateway.attemptPolicyConditions(ctx, observed, dispatch)
}

func (authority *sourcePublicationAuthority) checkCurrentPublication(ctx context.Context, policy brokercontracts.StoredAttemptPolicy) (string, error) {
	current := observedConditions(authority.attempt)
	if matchesAttemptPolicy(policy, authority.attempt) {
		bound, err := authority.gateway.currentConditions(ctx, current, policy)
		if err != nil {
			return "", err
		}
		current = bound
	}
	outcome, err := checkSourcePublication(ctx, authority.passed, current)
	if err != nil {
		return "", fmt.Errorf("check source publication under policy revision %q after admission under %q: %w", policy.PolicyRevision, authority.revision, err)
	}
	return outcome, nil
}
