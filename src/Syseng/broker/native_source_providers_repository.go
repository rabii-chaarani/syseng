package broker

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

type nativeSourceRepositoryProvider struct {
	selectionRequests chan *brokercontracts.RepositorySelectionResolutionCall
	selectionResults  chan *brokercontracts.RepositorySelectionResolutionResult
	requests          chan brokercontracts.RepositoryEvidenceCall
	results           chan brokercontracts.RepositoryEvidenceResult
}

func startNativeSourceRepositoryProvider(run *nativeSourceProviderRun, providers nativeGoProviders) nativeSourceRepositoryProvider {
	service := nativeSourceRepositoryProvider{
		selectionRequests: make(chan *brokercontracts.RepositorySelectionResolutionCall, 1),
		selectionResults:  make(chan *brokercontracts.RepositorySelectionResolutionResult, 1),
		requests:          make(chan brokercontracts.RepositoryEvidenceCall),
		results:           make(chan brokercontracts.RepositoryEvidenceResult),
	}
	port := brokercontracts.RepositoryEvidencePort{
		ResolveSelection: service.selectionRequests, ResolvedSelection: service.selectionResults,
		Request: service.requests, Result: service.results,
	}
	run.start("UC05 RepositoryAdapter", func() error {
		observe := func(ctx context.Context, call brokercontracts.RepositoryEvidenceCall) (brokercontracts.RepositoryEvidenceResult, error) {
			return providers.reader.ObserveGoModule(ctx, call, providers.goModule)
		}
		repositoryadapter.RunWithSelectionResolver(run.ctx, port, observe, providers.reader.ResolveSelection)
		return run.ctx.Err()
	})
	return service
}
