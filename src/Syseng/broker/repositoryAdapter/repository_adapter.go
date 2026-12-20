package repositoryAdapter

import (
	"context"
	"strings"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contractbase "github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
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
			result := resolveSelection(ctx, call, resolve)
			select {
			case <-ctx.Done():
				return
			case port.ResolvedSelection <- result:
			}
		case call, ok := <-port.Request:
			if !ok {
				return
			}

			result := repositoryObservation(ctx, call, observe)

			select {
			case <-ctx.Done():
				return
			case port.Result <- result:
			}
		}
	}
}

func resolveSelection(ctx context.Context, call *contracts.RepositorySelectionResolutionCall, resolve SelectionResolver) *contracts.RepositorySelectionResolutionResult {
	result := &contracts.RepositorySelectionResolutionResult{}
	if call == nil {
		blocker := "repository selection call is unavailable"
		result.Blocker = &blocker
		return result
	}
	result.Exchange = call.Exchange
	block := func(reason string) *contracts.RepositorySelectionResolutionResult {
		result.Blocker = &reason
		return result
	}
	switch {
	case strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "":
		return block("repository selection exchange is incomplete")
	case strings.TrimSpace(call.Caller.PrincipalId) == "" || strings.TrimSpace(call.Caller.ProjectId) == "" ||
		(call.Caller.Role != contractbase.CallerRoleAgent && call.Caller.Role != contractbase.CallerRoleEngineer):
		return block("repository selection caller is invalid")
	case ctx.Err() != nil:
		return block("repository selection was cancelled")
	case strings.TrimSpace(call.SnapshotKey) == "":
		return block("repository selection key is required")
	case call.BindTraceGraph != nil && *call.BindTraceGraph:
		return block("scope-only resolver cannot verify a trace graph binding")
	case resolve == nil:
		return block("repository selection resolver is unavailable")
	}

	scope, err := resolve(ctx, *call)
	switch {
	case ctx.Err() != nil:
		return block("repository selection was cancelled")
	case err != nil:
		return block("repository selection could not be resolved")
	case scope.ProjectId != call.Caller.ProjectId:
		return block("repository selection resolved outside the caller's project")
	case strings.TrimSpace(scope.SnapshotId) == "":
		return block("repository selection resolved without an immutable snapshot ID")
	default:
		result.Scope = &scope
		return result
	}
}
