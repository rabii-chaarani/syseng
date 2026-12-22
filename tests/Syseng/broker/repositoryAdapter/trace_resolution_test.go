package repositoryAdapter_test

import (
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
)

func TestMilestone5TraceResolution(t *testing.T) {
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "verified"}
	for _, mode := range []string{"disabled", "available", "unavailable", "mismatched"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
			if mode == "disabled" {
				t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "")
			}
			q := make(chan *bc.RepositorySelectionResolutionCall, 1)
			a := make(chan *bc.RepositorySelectionResolutionResult, 1)
			ex := bc.EvidenceExchange{InvocationId: "i", RequestId: "q"}
			q <- &bc.RepositorySelectionResolutionCall{Caller: api.AuthenticatedCaller{PrincipalId: "e", ProjectId: "p", Role: api.CallerRoleEngineer}, SnapshotKey: "alias", Exchange: ex, BindTraceGraph: new(true)}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			resolve := func(_ context.Context, c bc.RepositorySelectionResolutionCall) (bc.EvidenceScope, error) {
				return scope, nil
			}
			graph := func(_ context.Context, s bc.EvidenceScope) (bc.EvidenceScope, string, error) {
				if mode == "mismatched" {
					s.SnapshotId = "wrong"
				}
				if mode == "unavailable" {
					return s, "", nil
				}
				return s, "generation", nil
			}
			go repo.RunWithTraceResolver(ctx, bc.RepositoryEvidencePort{ResolveSelection: q, ResolvedSelection: a}, nil, resolve, graph)
			r := <-a
			if mode == "disabled" || mode == "mismatched" {
				if r.Blocker == nil || r.Scope != nil || r.TraceGraph != nil {
					t.Fatal(r)
				}
				return
			}
			if r.Exchange != ex || r.Scope == nil || *r.Scope != scope || r.TraceGraph == nil {
				t.Fatal(r)
			}
			g := r.TraceGraph
			if mode == "available" && (g.Generation == nil || *g.Generation != "generation" || g.Unavailable != nil) {
				t.Fatal(g)
			}
			if mode == "unavailable" && (g.Generation != nil || g.Unavailable == nil || !*g.Unavailable) {
				t.Fatal(g)
			}
		})
	}
}
