package repositoryAdapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func resolveSelection(ctx context.Context, call *contracts.RepositorySelectionResolutionCall, resolve SelectionResolver) *contracts.RepositorySelectionResolutionResult {
	result := &contracts.RepositorySelectionResolutionResult{}
	if call == nil {
		return selectionResolutionBlock(result, "repository selection call is unavailable")
	}
	result.Exchange = call.Exchange
	if reason := selectionRequestBlocker(ctx, call, resolve); reason != "" {
		return selectionResolutionBlock(result, reason)
	}
	scope, err := resolve(ctx, *call)
	if reason := resolvedSelectionBlocker(ctx, call, scope, err); reason != "" {
		return selectionResolutionBlock(result, reason)
	}
	result.Scope = &scope
	return result
}

func selectionResolutionBlock(result *contracts.RepositorySelectionResolutionResult, reason string) *contracts.RepositorySelectionResolutionResult {
	result.Blocker = &reason
	return result
}
