package repositoryAdapter_test

import (
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"slices"
	"testing"
)

func TestScopeOnlyResolverRefusesUnverifiedSelection(t *testing.T) {
	for _, tc := range []struct {
		key  string
		bind bool
	}{{" ", false}, {"revision", true}} {
		call := &bc.RepositorySelectionResolutionCall{Exchange: bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, Caller: api.AuthenticatedCaller{PrincipalId: "e", ProjectId: "p", Role: api.CallerRoleEngineer}, SnapshotKey: tc.key, BindTraceGraph: &tc.bind}
		got := roundTripSelection(t, call, func(ctx context.Context, port bc.RepositoryEvidencePort) {
			repo.RunWithSelectionResolver(ctx, port, nil, func(context.Context, bc.RepositorySelectionResolutionCall) (bc.EvidenceScope, error) {
				return bc.EvidenceScope{ProjectId: "p", SnapshotId: "rev1"}, nil
			})
		})
		if got.Exchange != call.Exchange || got.Blocker == nil || got.Scope != nil || got.TraceGraph != nil {
			t.Errorf("scope-only resolver accepted key %q with bind=%v: %+v", tc.key, tc.bind, got)
		}
	}
}

func TestEditTargetsRetainRevisionSpecificLocations(t *testing.T) {
	for _, tc := range []struct {
		revision string
		targets  []bc.EditEvidence
	}{
		{"rev1", []bc.EditEvidence{{QualifiedName: "alpha.Run", Location: "old.go:1"}, {QualifiedName: "beta.Run", Location: "removed.go:2"}}},
		{"rev2", []bc.EditEvidence{{QualifiedName: "alpha.Run", Location: "new.go:4"}}},
	} {
		call := bc.RepositoryEvidenceCall{Scope: bc.EvidenceScope{ProjectId: "p", SnapshotId: tc.revision}, UseCaseId: "UC13", Selection: []string{"Run"}, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: tc.revision}}
		targets := slices.Clone(tc.targets)
		calls := 0
		got := roundTripRepositoryEvidence(t, call, func(_ context.Context, request bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			calls++
			if request.UseCaseId != "UC13" || request.Scope != call.Scope || !slices.Equal(request.Selection, call.Selection) {
				t.Errorf("unexpected evidence request %+v", request)
			}
			return bc.RepositoryEvidenceResult{Scope: request.Scope, Exchange: request.Exchange, GraphGeneration: new("fixture-" + tc.revision), EditTargets: targets}, nil
		})
		targets[0].Location = "overwritten"
		if calls != 1 || !slices.Equal(got.EditTargets, tc.targets) || got.GraphGeneration == nil || *got.GraphGeneration != "fixture-"+tc.revision {
			t.Errorf("changed %s lookup %+v", tc.revision, got.EditTargets)
		}
	}
}
