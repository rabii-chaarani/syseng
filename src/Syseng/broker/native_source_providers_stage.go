package broker

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (providers nativeGoProviders) stage(ctx context.Context, invocationID string, call contracts.AgentDispatch) (staged *brokercontracts.StagedWorkflowResult, resultErr error) {
	return runNativeSourceInvocation(ctx, providers, invocationID, call)
}
