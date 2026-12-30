package repositoryAdapter_test

import (
	"context"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repo "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestRunWithTraceResolverBindsUC12SnapshotAndComparison(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
	scope := bc.EvidenceScope{ProjectId: "project", SnapshotId: "head"}
	exchange := &bc.EvidenceExchange{InvocationId: "invocation", RequestId: "request"}
	generation := "graph-generation"

	t.Run("snapshot", func(t *testing.T) {
		graphCalls := []bc.EvidenceScope{}
		providerCalls := 0
		got := runUC12Request(t, bc.RepositoryEvidenceCall{
			Scope: scope, Exchange: exchange, UseCaseId: "UC12", Uc12: bc.ReadImpactSnapshot{},
		}, func(_ context.Context, call bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			providerCalls++
			if _, ok := call.Uc12.(bc.ReadImpactSnapshot); !ok {
				t.Fatalf("provider received UC12 request %T", call.Uc12)
			}
			return bc.RepositoryEvidenceResult{
				Scope: scope, Exchange: exchange, GraphGeneration: &generation,
				Dependencies: &bc.RepositoryEvidence{Elements: modelvalue.List[string]{"head-element"}},
				Uc12:         bc.ImpactSnapshotObservation{},
			}, nil
		}, func(_ context.Context, gotScope bc.EvidenceScope) (bc.EvidenceScope, string, error) {
			graphCalls = append(graphCalls, gotScope)
			return gotScope, generation, nil
		})

		if len(graphCalls) != 1 || graphCalls[0] != scope {
			t.Fatalf("independent graph checks = %v, want one check for %v", graphCalls, scope)
		}
		if providerCalls != 1 {
			t.Fatalf("provider calls = %d, want one", providerCalls)
		}
		if got.Scope != scope || got.Exchange == nil || *got.Exchange != *exchange || got.GraphGeneration == nil || *got.GraphGeneration != generation {
			t.Fatalf("snapshot envelope = %#v", got)
		}
		if _, ok := got.Uc12.(bc.ImpactSnapshotObservation); !ok {
			t.Fatalf("snapshot reply = %T, want typed observation", got.Uc12)
		}
		if got.Dependencies == nil || len(got.Dependencies.Elements) != 1 || got.Dependencies.Elements[0] != "head-element" {
			t.Fatalf("snapshot evidence = %#v", got.Dependencies)
		}
	})

	t.Run("comparison reads head and base once", func(t *testing.T) {
		base := bc.EvidenceScope{ProjectId: scope.ProjectId, SnapshotId: "base"}
		graphCalls := []bc.EvidenceScope{}
		providerCalls := 0
		providerComparison := bc.CompletedImpactComparison{
			Base: base, BaseGraphGeneration: &generation,
			Delta: &bc.ObservedImpactDelta{ModifiedElements: modelvalue.List[string]{"changed-element"}},
		}
		got := runUC12Request(t, bc.RepositoryEvidenceCall{
			Scope: scope, Exchange: exchange, UseCaseId: "UC12",
			Uc12: bc.CompareCompletedImpactChange{Base: base},
		}, func(_ context.Context, call bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			providerCalls++
			request, ok := call.Uc12.(bc.CompareCompletedImpactChange)
			if !ok || request.Base != base {
				t.Fatalf("provider received UC12 request %#v", call.Uc12)
			}
			return bc.RepositoryEvidenceResult{
				Scope: scope, Exchange: exchange, GraphGeneration: &generation, Uc12: providerComparison,
			}, nil
		}, func(_ context.Context, gotScope bc.EvidenceScope) (bc.EvidenceScope, string, error) {
			graphCalls = append(graphCalls, gotScope)
			return gotScope, generation, nil
		})

		if len(graphCalls) != 2 || graphCalls[0] != scope || graphCalls[1] != base {
			t.Fatalf("independent base/head graph checks = %v, want two checks for %v", graphCalls, scope)
		}
		if providerCalls != 1 {
			t.Fatalf("provider calls = %d, want one", providerCalls)
		}
		if got.Scope != scope || got.Exchange == nil || *got.Exchange != *exchange || got.GraphGeneration == nil || *got.GraphGeneration != generation {
			t.Fatalf("comparison envelope = %#v", got)
		}
		comparison, ok := got.Uc12.(bc.CompletedImpactComparison)
		if !ok || comparison.Base != base || comparison.BaseGraphGeneration == nil || *comparison.BaseGraphGeneration != generation || comparison.Delta == nil || len(comparison.Delta.ModifiedElements) != 1 || comparison.Delta.ModifiedElements[0] != "changed-element" {
			t.Fatalf("comparison reply = %#v", got.Uc12)
		}
		providerComparison.Delta.ModifiedElements[0] = "provider-mutated"
		if comparison.Delta.ModifiedElements[0] != "changed-element" {
			t.Fatal("adapter returned provider-owned comparison memory")
		}
	})
}

func TestRunWithTraceResolverGuardsUC12AndEchoesComparisonGaps(t *testing.T) {
	scope := bc.EvidenceScope{ProjectId: "project", SnapshotId: "head"}
	base := bc.EvidenceScope{ProjectId: "project", SnapshotId: "base"}
	exchange := &bc.EvidenceExchange{InvocationId: "invocation", RequestId: "request"}

	t.Run("disabled flag keeps both comparison scopes without observing", func(t *testing.T) {
		t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "")
		providerCalls, graphCalls := 0, 0
		got := runUC12Request(t, bc.RepositoryEvidenceCall{
			Scope: scope, Exchange: exchange, UseCaseId: "UC12", Uc12: bc.CompareCompletedImpactChange{Base: base},
		}, func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			providerCalls++
			return bc.RepositoryEvidenceResult{}, nil
		}, func(context.Context, bc.EvidenceScope) (bc.EvidenceScope, string, error) {
			graphCalls++
			return scope, "generation", nil
		})

		comparison, ok := got.Uc12.(bc.CompletedImpactComparison)
		if !ok || got.Scope != scope || got.Exchange == nil || *got.Exchange != *exchange || comparison.Base != base || comparison.Delta != nil || len(got.Gaps) == 0 {
			t.Fatalf("disabled comparison result = %#v", got)
		}
		if providerCalls != 0 || graphCalls != 0 {
			t.Fatalf("disabled UC12 calls: provider=%d graph=%d, want zero", providerCalls, graphCalls)
		}
	})

	t.Run("comparison gap echoes both scopes", func(t *testing.T) {
		t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
		headGeneration, baseGeneration := "head-generation", "base-generation"
		got := runUC12Request(t, bc.RepositoryEvidenceCall{
			Scope: scope, Exchange: exchange, UseCaseId: "UC12", Uc12: bc.CompareCompletedImpactChange{Base: base},
		}, func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			return bc.RepositoryEvidenceResult{
				Scope: scope, Exchange: exchange, GraphGeneration: &headGeneration,
				Uc12: bc.CompletedImpactComparison{Base: base, BaseGraphGeneration: &baseGeneration, DisputedRelations: modelvalue.List[string]{"relation-1"}},
				Gaps: modelvalue.List[string]{"provider could not establish the delta"},
			}, nil
		}, func(_ context.Context, gotScope bc.EvidenceScope) (bc.EvidenceScope, string, error) {
			if gotScope == scope {
				return gotScope, headGeneration, nil
			}
			return gotScope, baseGeneration, nil
		})

		comparison, ok := got.Uc12.(bc.CompletedImpactComparison)
		if !ok || got.Scope != scope || got.Exchange == nil || *got.Exchange != *exchange || comparison.Base != base || comparison.Delta != nil {
			t.Fatalf("gap comparison result = %#v", got)
		}
		if len(got.Gaps) != 1 || got.Gaps[0] != "provider could not establish the delta" || len(comparison.DisputedRelations) != 1 {
			t.Fatalf("gap details = %#v, %#v", got.Gaps, comparison.DisputedRelations)
		}
	})

	t.Run("non UC12 request rejects a typed payload", func(t *testing.T) {
		t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
		providerCalls := 0
		got := runUC12Request(t, bc.RepositoryEvidenceCall{
			Scope: scope, Exchange: exchange, UseCaseId: "UC09", Uc12: bc.ReadImpactSnapshot{},
		}, func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			providerCalls++
			return bc.RepositoryEvidenceResult{}, nil
		}, nil)
		if got.Uc12 != nil || len(got.Gaps) == 0 || providerCalls != 0 {
			t.Fatalf("mixed request result = %#v (provider calls %d)", got, providerCalls)
		}
	})

	t.Run("legacy UC12 request rejects a typed reply", func(t *testing.T) {
		t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
		generation := "legacy-generation"
		got := runUC12Request(t, bc.RepositoryEvidenceCall{Scope: scope, Exchange: exchange, UseCaseId: "UC12"},
			func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
				return bc.RepositoryEvidenceResult{Scope: scope, Exchange: exchange, GraphGeneration: &generation, Uc12: bc.ImpactSnapshotObservation{}}, nil
			}, nil)
		if got.Uc12 != nil || got.Scope != scope || len(got.Gaps) == 0 {
			t.Fatalf("mixed reply result = %#v", got)
		}
	})
}

func runUC12Request(t *testing.T, call bc.RepositoryEvidenceCall, observe func(context.Context, bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error), graph repo.GraphResolver) bc.RepositoryEvidenceResult {
	t.Helper()
	requests := make(chan bc.RepositoryEvidenceCall, 1)
	results := make(chan bc.RepositoryEvidenceResult, 1)
	requests <- call
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		repo.RunWithTraceResolver(ctx, bc.RepositoryEvidencePort{Request: requests, Result: results}, observe, nil, graph)
	}()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("repository adapter did not stop after cancellation")
		}
	}()
	select {
	case result := <-results:
		return result
	case <-time.After(time.Second):
		t.Fatal("repository adapter did not return UC12 evidence")
		return bc.RepositoryEvidenceResult{}
	}
}

func TestUC12ComparisonBoundaries(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
	head := bc.EvidenceScope{ProjectId: "project", SnapshotId: "head"}
	for _, mode := range []string{"gap", "mixed snapshot", "empty self", "contradictory self", "wrong head", "wrong base", "wrong exchange", "wrong generation", "missing generation", "stale gap"} {
		t.Run(mode, func(t *testing.T) {
			base := bc.EvidenceScope{ProjectId: "project", SnapshotId: "base"}
			if mode == "empty self" || mode == "contradictory self" {
				base = head
			}
			exchange := bc.EvidenceExchange{InvocationId: "original", RequestId: "comparison"}
			call := bc.RepositoryEvidenceCall{Scope: head, Exchange: &exchange, UseCaseId: "UC12", Uc12: bc.CompareCompletedImpactChange{Base: base}}
			observed := 0
			result := runUC12Request(t, call, func(_ context.Context, q bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
				observed++
				r := bc.RepositoryEvidenceResult{Scope: q.Scope, Exchange: q.Exchange, GraphGeneration: new("head")}
				c := bc.CompletedImpactComparison{Base: base, BaseGraphGeneration: new(base.SnapshotId), Delta: &bc.ObservedImpactDelta{}}
				switch mode {
				case "gap":
					c.Delta = nil
					c.BaseGraphGeneration = nil
					r.GraphGeneration = nil
					c.DisputedRelations = []string{"disputed"}
					r.Gaps = []string{"comparison unavailable"}
				case "mixed snapshot":
					r.Dependencies = &bc.RepositoryEvidence{Elements: []string{"untrusted"}}
				case "contradictory self":
					c.Delta.ModifiedElements = []string{"changed"}
					c.DisputedRelations = []string{"current"}
				case "wrong head":
					r.Scope.SnapshotId = "other"
				case "wrong base":
					c.Base.SnapshotId = "other"
				case "wrong exchange":
					r.Exchange.RequestId = "other"
				case "stale gap":
					c.Delta = nil
					c.DisputedRelations = []string{"current"}
					c.BaseGraphGeneration = new("stale")
				case "wrong generation":
					c.DisputedRelations = []string{"current"}
					c.BaseGraphGeneration = new("another")
				case "missing generation":
					c.BaseGraphGeneration = nil
				}
				r.Uc12 = c
				return r, nil
			}, func(_ context.Context, s bc.EvidenceScope) (bc.EvidenceScope, string, error) {
				return s, s.SnapshotId, nil
			})
			got, ok := result.Uc12.(bc.CompletedImpactComparison)
			if observed != 1 || !ok || got.Base != base || result.Scope != head || result.Exchange == nil || *result.Exchange != exchange || exchange.RequestId != "comparison" || result.Dependencies != nil {
				t.Fatalf("scope or channel mix: %+v", result)
			}
			if mode == "empty self" {
				if got.Delta == nil || len(result.Gaps) != 0 {
					t.Fatalf("empty delta lost: %+v", result)
				}
				return
			}
			if got.Delta != nil || len(result.Gaps) == 0 {
				t.Fatalf("conflicting delta accepted: %+v", got)
			}
			if mode != "gap" && len(got.DisputedRelations) != 0 {
				t.Fatalf("stale dispute changed current graph: %+v", got)
			}
			if mode == "gap" && (len(got.DisputedRelations) != 1 || got.DisputedRelations[0] != "disputed") {
				t.Fatalf("lost dispute: %+v", got)
			}
		})
	}
}

func TestUC12SnapshotAbsentVersusEmpty(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}
	call := bc.RepositoryEvidenceCall{Scope: scope, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "lookup"}, UseCaseId: "UC12", Uc12: bc.ReadImpactSnapshot{}}
	for _, graph := range []*bc.RepositoryEvidence{nil, {}} {
		r := runUC12Request(t, call, func(_ context.Context, q bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
			return bc.RepositoryEvidenceResult{Scope: q.Scope, Exchange: q.Exchange, GraphGeneration: new("g"), Uc12: bc.ImpactSnapshotObservation{}, Dependencies: graph}, nil
		}, func(_ context.Context, s bc.EvidenceScope) (bc.EvidenceScope, string, error) { return s, "g", nil })
		if (graph == nil) != (r.Dependencies == nil) || (graph == nil) != (len(r.Gaps) > 0) {
			t.Fatalf("missing versus empty snapshot: %+v", r)
		}
	}
}
