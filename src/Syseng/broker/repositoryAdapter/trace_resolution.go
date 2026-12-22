package repositoryAdapter

import (
	"context"
	"os"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// GraphResolver returns the observed snapshot and its generation. An empty
// generation explicitly denotes unavailable evidence for that snapshot.
type GraphResolver func(context.Context, bc.EvidenceScope) (bc.EvidenceScope, string, error)

func resolveTraceScope(ctx context.Context, c *bc.RepositorySelectionResolutionCall, resolve SelectionResolver, graph GraphResolver) *bc.RepositorySelectionResolutionResult {
	if c == nil || c.BindTraceGraph == nil || !*c.BindTraceGraph || graph == nil {
		return resolveSelection(ctx, c, resolve)
	}
	refuse := func() *bc.RepositorySelectionResolutionResult {
		return selectionResolutionBlock(&bc.RepositorySelectionResolutionResult{Exchange: c.Exchange}, "cannot establish the trace graph binding")
	}
	if os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" || c.Caller.Role != api.CallerRoleEngineer {
		return refuse()
	}
	selection := *c
	selection.BindTraceGraph = nil
	result := resolveSelection(ctx, &selection, resolve)
	if result.Scope == nil {
		return result
	}
	observed, generation, err := graph(ctx, *result.Scope)
	if err != nil || ctx.Err() != nil || observed != *result.Scope || strings.TrimSpace(generation) != generation {
		return refuse()
	}
	result.TraceGraph = &bc.TraceRepositoryGraphSelection{Generation: &generation}
	if generation == "" {
		result.TraceGraph = &bc.TraceRepositoryGraphSelection{Unavailable: new(true)}
	}
	return result
}
