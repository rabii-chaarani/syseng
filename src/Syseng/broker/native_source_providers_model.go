package broker

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
)

type nativeSourceModelProvider struct {
	selectionRequests chan *brokercontracts.ModelSelectionResolutionCall
	selectionResults  chan *brokercontracts.ModelSelectionResolutionResult
	requests          chan brokercontracts.ModelEvidenceCall
	results           chan brokercontracts.ModelEvidenceResult
}

func startNativeSourceModelProvider(run *nativeSourceProviderRun, sysml string, scope brokercontracts.EvidenceScope, root string) nativeSourceModelProvider {
	service := nativeSourceModelProvider{
		selectionRequests: make(chan *brokercontracts.ModelSelectionResolutionCall, 1),
		selectionResults:  make(chan *brokercontracts.ModelSelectionResolutionResult, 1),
		requests:          make(chan brokercontracts.ModelEvidenceCall),
		results:           make(chan brokercontracts.ModelEvidenceResult),
	}
	port := brokercontracts.ModelEvidencePort{
		ResolveSelection: service.selectionRequests, ResolvedSelection: service.selectionResults,
		Request: service.requests, Result: service.results,
	}
	run.start("UC05 ModelAdapter", func() error {
		return (modeladapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root}).Run(run.ctx, port)
	})
	return service
}
