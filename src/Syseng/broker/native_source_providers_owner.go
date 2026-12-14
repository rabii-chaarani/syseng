package broker

import (
	"context"

	artifactgeneration "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func runNativeSourceOwner(run *nativeSourceProviderRun, dispatch brokercontracts.WorkflowDispatch,
	model nativeSourceModelProvider, repository nativeSourceRepositoryProvider,
) (*brokercontracts.StagedWorkflowResult, error) {
	var staged *brokercontracts.StagedWorkflowResult
	gateway := func(ctx context.Context, peer brokercontracts.WorkflowDispatchPortPeer) error {
		startNativeSourceEvidenceBridges(run, peer, model, repository)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case peer.Dispatch <- dispatch:
		}
		var err error
		staged, err = receiveNativeSourceOwnerStage(ctx, peer.Staged)
		return err
	}
	owner := func(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
		return artifactgeneration.RunSourceGenerationOwner(ctx, port, func() (brokercontracts.EvidenceExchange, error) {
			return nativeSourceEvidenceExchange(dispatch.InvocationId)
		})
	}
	if err := WithGenerationOperations(run.ctx, gateway, owner); err != nil {
		return nil, err
	}
	return staged, nil
}
