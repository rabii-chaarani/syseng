package gateway

import (
	"context"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"strings"
)

func (p ReviewProviders) selectTrace(ctx context.Context, d *bc.WorkflowDispatch, s api.SnapshotSelection) error {
	ex := engineerExchange(d.InvocationId, "repository-selection")
	req := &bc.RepositorySelectionResolutionCall{Exchange: ex, Caller: d.Caller, SnapshotKey: s.SnapshotKey, BindTraceGraph: new(true)}
	q := make(chan *bc.RepositorySelectionResolutionCall)
	a := make(chan *bc.RepositorySelectionResolutionResult)
	r, err := runEngineerProviderOperation(ctx, "resolve trace", p.Repository, bc.RepositoryEvidencePort{ResolveSelection: q, ResolvedSelection: a}, q, a, req)
	if err != nil {
		return err
	}
	if r == nil || r.Exchange != ex || r.Blocker != nil || r.Scope == nil || r.Scope.ProjectId != d.Caller.ProjectId || strings.TrimSpace(r.Scope.SnapshotId) == "" || r.TraceGraph == nil {
		return errors.New("unmatched trace resolution")
	}
	g := r.TraceGraph
	switch {
	case g.Generation != nil && strings.TrimSpace(*g.Generation) != "" && (g.Unavailable == nil || !*g.Unavailable):
		d.TraceRepositoryGraph = &bc.TraceRepositoryGraphSelection{Generation: new(*g.Generation)}
	case g.Generation == nil && g.Unavailable != nil && *g.Unavailable:
		d.TraceRepositoryGraph = &bc.TraceRepositoryGraphSelection{Unavailable: new(true)}
	default:
		return errors.New("invalid trace generation receipt")
	}
	d.RepositoryEvidenceScope = new(*r.Scope)
	return nil
}
