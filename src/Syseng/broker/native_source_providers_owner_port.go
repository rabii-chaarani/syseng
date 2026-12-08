package broker

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

type nativeSourceOwnerLanes struct {
	port               brokercontracts.WorkflowDispatchPort
	staged             <-chan *brokercontracts.StagedWorkflowResult
	modelRequests      <-chan *brokercontracts.ModelEvidenceCall
	modelEvidence      chan<- *brokercontracts.ModelEvidenceResult
	repositoryRequests <-chan *brokercontracts.RepositoryEvidenceCall
	repositoryEvidence chan<- *brokercontracts.RepositoryEvidenceResult
}

func nativeSourceOwnerPort(dispatch brokercontracts.WorkflowDispatch) nativeSourceOwnerLanes {
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	modelRequests := make(chan *brokercontracts.ModelEvidenceCall)
	modelEvidence := make(chan *brokercontracts.ModelEvidenceResult)
	repositoryRequests := make(chan *brokercontracts.RepositoryEvidenceCall)
	repositoryEvidence := make(chan *brokercontracts.RepositoryEvidenceResult)
	port := brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatches, Staged: staged,
		ModelRequest: modelRequests, ModelEvidence: modelEvidence,
		RepositoryRequest: repositoryRequests, RepositoryEvidence: repositoryEvidence,
	}
	dispatches <- dispatch
	close(dispatches)
	return nativeSourceOwnerLanes{
		port: port, staged: staged,
		modelRequests: modelRequests, modelEvidence: modelEvidence,
		repositoryRequests: repositoryRequests, repositoryEvidence: repositoryEvidence,
	}
}

func startNativeSourceEvidenceBridges(run *nativeSourceProviderRun, lanes nativeSourceOwnerLanes,
	model nativeSourceModelProvider, repository nativeSourceRepositoryProvider,
) {
	run.start("UC05 model evidence bridge", func() error { return model.bridge(run.ctx, lanes.modelRequests, lanes.modelEvidence) })
	run.start("UC05 repository evidence bridge", func() error { return repository.bridge(run.ctx, lanes.repositoryRequests, lanes.repositoryEvidence) })
}
