package optionalpins

import (
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestProviderEvidenceContracts(t *testing.T) {
	var model contracts.ModelSelection
	var snapshot contracts.SnapshotSelection
	_ = model.ModelEntry
	_ = model.SnapshotKey
	_ = snapshot.SnapshotKey

	var modelPort brokercontracts.ModelEvidencePort
	var _ <-chan *brokercontracts.ModelSelectionResolutionCall = modelPort.ResolveSelection
	var _ chan<- *brokercontracts.ModelSelectionResolutionResult = modelPort.ResolvedSelection
	var _ <-chan brokercontracts.ModelEvidenceCall = modelPort.Request
	var _ chan<- brokercontracts.ModelEvidenceResult = modelPort.Result

	var repositoryPort brokercontracts.RepositoryEvidencePort
	var _ <-chan *brokercontracts.RepositorySelectionResolutionCall = repositoryPort.ResolveSelection
	var _ chan<- *brokercontracts.RepositorySelectionResolutionResult = repositoryPort.ResolvedSelection
	var _ <-chan brokercontracts.RepositoryEvidenceCall = repositoryPort.Request
	var _ chan<- brokercontracts.RepositoryEvidenceResult = repositoryPort.Result

	var modelResolution brokercontracts.ModelSelectionResolutionCall
	_ = modelResolution.Exchange.InvocationId
	_ = modelResolution.Exchange.RequestId
	_ = modelResolution.Caller.ProjectId
	_ = modelResolution.SnapshotKey
	_ = modelResolution.ModelEntry
	var modelResolved brokercontracts.ModelSelectionResolutionResult
	var _ *brokercontracts.BoundModelSelection = modelResolved.Bound
	_ = modelResolved.Blocker

	var repositoryResolution brokercontracts.RepositorySelectionResolutionCall
	_ = repositoryResolution.Exchange.InvocationId
	_ = repositoryResolution.Exchange.RequestId
	_ = repositoryResolution.Caller.ProjectId
	_ = repositoryResolution.SnapshotKey
	var repositoryResolved brokercontracts.RepositorySelectionResolutionResult
	var _ *brokercontracts.EvidenceScope = repositoryResolved.Scope
	_ = repositoryResolved.Blocker

	var modelRequest brokercontracts.ModelEvidenceCall
	var _ brokercontracts.EvidenceScope = modelRequest.Scope
	var _ *brokercontracts.EvidenceExchange = modelRequest.Exchange
	_ = modelRequest.ModelEntry
	_ = brokercontracts.ModelEvidenceOperationInspectStructure
	_ = brokercontracts.ModelEvidenceOperationInspectFeatures
	_ = modelRequest.FeatureSelection
	var modelResult brokercontracts.ModelEvidenceResult
	_ = modelResult.SubmittedModel
	var _ modelvalue.List[brokercontracts.FeatureEvidence] = modelResult.Features
	_ = modelResult.FeatureLookupComplete

	var repositoryRequest brokercontracts.RepositoryEvidenceCall
	var _ brokercontracts.EvidenceScope = repositoryRequest.Scope
	var _ *brokercontracts.EvidenceExchange = repositoryRequest.Exchange
	var _ *brokercontracts.BoundModelSelection = repositoryRequest.RelatedModel
	var repositoryResult brokercontracts.RepositoryEvidenceResult
	var _ *brokercontracts.BoundModelSelection = repositoryResult.MatchedModel
	_ = repositoryResult.MatchedFeatureKey
	_ = repositoryResult.Features
	_ = repositoryResult.Links

	var dispatch brokercontracts.WorkflowDispatch
	var _ *brokercontracts.BoundModelSelection = dispatch.ModelEvidenceSelection
	var _ *brokercontracts.EvidenceScope = dispatch.RepositoryEvidenceScope
	_ = t
}
