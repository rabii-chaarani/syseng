package repositoryAdapter_test

import (
	"context"
	"strings"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestRunBindsEvidenceToRequestedSnapshotAndGraphGeneration(t *testing.T) {
	requested := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("a", 40)}
	graphGeneration := "generation-current"
	staleGeneration := "generation-stale"
	evidence := func(scope contracts.EvidenceScope, generation *string) contracts.RepositoryEvidenceResult {
		return contracts.RepositoryEvidenceResult{
			Scope:           scope,
			GraphGeneration: generation,
			Dependencies:    &contracts.RepositoryEvidence{Elements: modelvalue.List[string]{"from-graph"}},
		}
	}

	cases := []struct {
		name        string
		observation contracts.RepositoryEvidenceResult
		wantGap     bool
	}{
		{name: "matching immutable snapshot and generation", observation: evidence(requested, &graphGeneration)},
		{name: "different project is a scoped gap", observation: evidence(contracts.EvidenceScope{ProjectId: "project-b", SnapshotId: requested.SnapshotId}, &staleGeneration), wantGap: true},
		{name: "different git snapshot is a scoped gap", observation: evidence(contracts.EvidenceScope{ProjectId: requested.ProjectId, SnapshotId: strings.Repeat("b", 40)}, &staleGeneration), wantGap: true},
		{name: "unavailable generation is a scoped gap", observation: evidence(requested, nil), wantGap: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			requests := make(chan contracts.RepositoryEvidenceCall)
			results := make(chan contracts.RepositoryEvidenceResult)
			port := contracts.RepositoryEvidencePort{Request: requests, Result: results}
			done := make(chan struct{})
			var observedScope contracts.EvidenceScope
			go func() {
				defer close(done)
				repositoryAdapter.Run(ctx, port, func(_ context.Context, call contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
					observedScope = call.Scope
					return tc.observation, nil
				})
			}()

			select {
			case requests <- contracts.RepositoryEvidenceCall{Scope: requested, UseCaseId: "UC12"}:
			case <-time.After(time.Second):
				t.Fatal("adapter did not receive the typed request")
			}

			var got contracts.RepositoryEvidenceResult
			select {
			case got = <-results:
			case <-time.After(time.Second):
				t.Fatal("adapter did not return the typed result")
			}

			cancel()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("adapter did not stop after cancellation")
			}

			if observedScope != requested {
				t.Fatalf("graph query scope = %#v, want %#v", observedScope, requested)
			}
			if got.Scope != requested {
				t.Fatalf("result scope = %#v, want requested scope %#v", got.Scope, requested)
			}
			if (len(got.Gaps) > 0) != tc.wantGap {
				t.Fatalf("result gaps = %v, want gap=%t", got.Gaps, tc.wantGap)
			}

			if tc.wantGap {
				if got.GraphGeneration != nil || hasEvidence(got) {
					t.Fatalf("scoped gap retained stale generation or evidence: %#v", got)
				}
				return
			}
			if got.GraphGeneration == nil || *got.GraphGeneration != graphGeneration {
				t.Fatalf("result generation = %v, want %q", got.GraphGeneration, graphGeneration)
			}
			if got.Dependencies == nil || len(got.Dependencies.Elements) != 1 || got.Dependencies.Elements[0] != "from-graph" {
				t.Fatalf("matching graph evidence was not returned: %#v", got.Dependencies)
			}
		})
	}
}

func hasEvidence(result contracts.RepositoryEvidenceResult) bool {
	return len(result.Features) > 0 || len(result.Links) > 0 || result.Change != nil || result.Dependencies != nil || len(result.EditTargets) > 0 || result.Examination != nil
}
