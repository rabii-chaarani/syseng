package broker

import (
	artifactgeneration "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func runNativeSourceOwner(run *nativeSourceProviderRun, dispatch brokercontracts.WorkflowDispatch,
	model nativeSourceModelProvider, repository nativeSourceRepositoryProvider,
) (*brokercontracts.StagedWorkflowResult, error) {
	lanes := nativeSourceOwnerPort(dispatch)
	startNativeSourceEvidenceBridges(run, lanes, model, repository)
	if err := artifactgeneration.RunSourceGenerationOwner(run.ctx, lanes.port, func() (brokercontracts.EvidenceExchange, error) {
		return nativeSourceEvidenceExchange(dispatch.InvocationId)
	}); err != nil {
		return nil, err
	}
	return receiveNativeSourceOwnerStage(lanes.staged)
}
