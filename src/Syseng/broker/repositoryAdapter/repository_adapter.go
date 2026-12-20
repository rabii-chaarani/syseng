package repositoryAdapter

import (
	"context"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// SelectionResolver supplies a trusted mapping from opaque keys to immutable scopes.
type SelectionResolver func(context.Context, contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error)

// Run serves scoped repository evidence requests using the supplied provider observation.
func Run(ctx context.Context, port contracts.RepositoryEvidencePort, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error)) {
	run(ctx, port, observe, nil)
}

// RunWithSelectionResolver also resolves typed selections through the configured trusted resolver.
func RunWithSelectionResolver(ctx context.Context, port contracts.RepositoryEvidencePort, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error), resolve SelectionResolver) {
	run(ctx, port, observe, resolve)
}

func run(ctx context.Context, port contracts.RepositoryEvidencePort, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error), resolve SelectionResolver) {
	resolveRequests := port.ResolveSelection
	if port.ResolvedSelection == nil {
		resolveRequests = nil
	}
	for {
		select {
		case <-ctx.Done():
			return
		case call, ok := <-resolveRequests:
			if !ok {
				resolveRequests = nil
				continue
			}
			if !deliver(ctx, port.ResolvedSelection, resolveSelection(ctx, call, resolve)) {
				return
			}
		case call, ok := <-port.Request:
			if !ok {
				return
			}
			if !deliver(ctx, port.Result, repositoryObservation(ctx, call, observe)) {
				return
			}
		}
	}
}

func deliver[T any](ctx context.Context, out chan<- T, result T) bool {
	select {
	case <-ctx.Done():
		return false
	case out <- result:
		return true
	}
}
