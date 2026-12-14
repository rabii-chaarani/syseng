package broker

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func startNativeSourceEvidenceBridges(run *nativeSourceProviderRun, peer brokercontracts.WorkflowDispatchPortPeer,
	model nativeSourceModelProvider, repository nativeSourceRepositoryProvider,
) {
	run.start("UC05 model evidence bridge", func() error {
		return model.bridge(run.ctx, peer.ModelRequest, peer.ModelEvidence)
	})
	run.start("UC05 repository evidence bridge", func() error {
		return repository.bridge(run.ctx, peer.RepositoryRequest, peer.RepositoryEvidence)
	})
}
