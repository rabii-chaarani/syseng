package gateway

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func observedConditions(attempt contracts.AgentAttempt) gatewaycontracts.AttemptConditions {
	return gatewaycontracts.AttemptConditions{
		AttemptId: attempt.AttemptId, Operation: attempt.Operation, Route: attempt.ActualRoute,
	}
}

func (gateway *OperationGateway) attemptPolicyConditions(ctx context.Context, observed contracts.AgentAttempt, dispatch contracts.AgentDispatch) (gatewaycontracts.AttemptConditions, string, error) {
	conditions := observedConditions(observed)
	if !gateway.matchesObservedAttempt(dispatch, observed) {
		return conditions, "", nil
	}
	policy, found, err := gateway.readPolicy(ctx, dispatch.Attempt)
	if !found || err != nil {
		return conditions, "", err
	}
	conditions, err = gateway.currentConditions(ctx, conditions, *policy)
	return conditions, policy.PolicyRevision, err
}

func (gateway *OperationGateway) currentConditions(ctx context.Context, conditions gatewaycontracts.AttemptConditions, policy brokercontracts.StoredAttemptPolicy) (gatewaycontracts.AttemptConditions, error) {
	if gateway.ToolAvailable != nil {
		available, err := gateway.ToolAvailable(ctx, policy.RequiredTool)
		conditions.ToolAvailable = available && err == nil
	}
	if err := ctx.Err(); err != nil {
		return conditions, err
	}
	conditions.Workflow = policy.Workflow
	conditions.Step = policy.Step
	conditions.RequiredTool = policy.RequiredTool
	conditions.RequiredStep = policy.RequiredStep
	conditions.StepPermits = policy.StepPermits
	return conditions, nil
}
