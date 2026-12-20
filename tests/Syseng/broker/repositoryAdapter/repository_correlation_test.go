package repositoryAdapter_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestRunRejectsRepositoryEvidenceWithUncorrelatedExchange(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("a", 40)}
	wantExchange := contracts.EvidenceExchange{InvocationId: "invocation-a", RequestId: "request-a"}
	otherExchange := contracts.EvidenceExchange{InvocationId: "invocation-b", RequestId: "request-b"}
	generation := "graph-current"

	cases := []struct {
		name    string
		observe func(contracts.RepositoryEvidenceCall) contracts.RepositoryEvidenceResult
	}{
		{
			name: "provider echoes another exchange",
			observe: func(contracts.RepositoryEvidenceCall) contracts.RepositoryEvidenceResult {
				return contracts.RepositoryEvidenceResult{
					Scope: scope, Exchange: &otherExchange, GraphGeneration: &generation,
					Dependencies: &contracts.RepositoryEvidence{Elements: modelvalue.List[string]{"unrelated"}},
				}
			},
		},
		{
			name: "provider mutates the observed exchange",
			observe: func(call contracts.RepositoryEvidenceCall) contracts.RepositoryEvidenceResult {
				call.Exchange.InvocationId = otherExchange.InvocationId
				return contracts.RepositoryEvidenceResult{
					Scope: scope, Exchange: call.Exchange, GraphGeneration: &generation,
					Dependencies: &contracts.RepositoryEvidence{Elements: modelvalue.List[string]{"unrelated"}},
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requestedExchange := wantExchange
			got := roundTripRepositoryEvidence(t, contracts.RepositoryEvidenceCall{
				Scope: scope, Exchange: &requestedExchange, UseCaseId: "UC12",
			}, func(_ context.Context, call contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
				return tc.observe(call), nil
			})

			if got.Scope != scope || got.Exchange == nil || *got.Exchange != wantExchange || len(got.Gaps) == 0 {
				t.Fatalf("uncorrelated evidence result = %#v, want a gap correlated to scope %v and exchange %v", got, scope, wantExchange)
			}
			if got.GraphGeneration != nil || got.Dependencies != nil || len(got.Features) != 0 || len(got.Links) != 0 || got.Change != nil || len(got.EditTargets) != 0 || got.Examination != nil {
				t.Fatalf("uncorrelated evidence was retained: %#v", got)
			}
		})
	}
}

func TestRunPinsUC09GraphEvidenceToResolvedGeneration(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("a", 40)}
	model := contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/system.sysml"}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-9", RequestId: "request-9"}
	pinnedGeneration := "graph-generation-for-snapshot-a"
	staleGeneration := "graph-generation-for-another-revision"
	binding := contracts.TraceEvidenceBinding{
		Model: model, Repository: scope,
		Graph:        contracts.TraceRepositoryGraphSelection{Generation: &pinnedGeneration},
		EndpointKind: contracts.EndpointKindFunctionEndpoint,
		SelectionKey: "same-name-function",
	}
	call := contracts.RepositoryEvidenceCall{Scope: scope, Exchange: &exchange, UseCaseId: "UC09", TraceSelection: &binding}

	got := roundTripRepositoryEvidence(t, call, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		return contracts.RepositoryEvidenceResult{
			Scope: request.Scope, Exchange: request.Exchange, GraphGeneration: &staleGeneration,
			TraceSelection: &contracts.TraceEndpointLookupResult{
				PinnedSelection:        *request.TraceSelection,
				EstablishedEndpointIds: modelvalue.List[string]{"same-name-function@old-location"},
				Complete:               true,
			},
		}, nil
	})

	if got.Scope != scope || got.Exchange == nil || *got.Exchange != exchange || len(got.Gaps) == 0 {
		t.Fatalf("stale UC09 result = %#v, want a request-correlated gap", got)
	}
	if got.GraphGeneration != nil || got.TraceSelection != nil || got.TraceLinks != nil || len(got.Features) != 0 || len(got.Links) != 0 {
		t.Fatalf("stale UC09 graph evidence was retained: %#v", got)
	}
}

func TestRunDistinguishesUC09EmptyAndUnavailableEvidenceFromMissingResponse(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("d", 40)}
	model := contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/system.sysml"}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-09", RequestId: "request-09"}
	generation := "graph-generation-d"
	available := contracts.TraceEvidenceBinding{
		Model: model, Repository: scope,
		Graph:        contracts.TraceRepositoryGraphSelection{Generation: &generation},
		EndpointKind: contracts.EndpointKindFunctionEndpoint, SelectionKey: "selected-function",
	}
	unavailable := contracts.TraceEvidenceBinding{
		Model: model, Repository: scope,
		Graph:        contracts.TraceRepositoryGraphSelection{Unavailable: boolPointer(true)},
		EndpointKind: contracts.EndpointKindFunctionEndpoint, SelectionKey: "selected-function",
	}
	wrongSelection := available
	wrongSelection.SelectionKey = "another-function"

	cases := []struct {
		name        string
		binding     contracts.TraceEvidenceBinding
		observation contracts.RepositoryEvidenceResult
		wantGap     bool
	}{
		{
			name:    "complete empty lookup is proven evidence",
			binding: available,
			observation: contracts.RepositoryEvidenceResult{
				Scope: scope, Exchange: &exchange, GraphGeneration: &generation,
				TraceSelection: &contracts.TraceEndpointLookupResult{PinnedSelection: available, Complete: true},
			},
		},
		{
			name:    "missing typed lookup is a gap",
			binding: available,
			observation: contracts.RepositoryEvidenceResult{
				Scope: scope, Exchange: &exchange, GraphGeneration: &generation,
			},
			wantGap: true,
		},
		{
			name:    "lookup for a different selection is a gap",
			binding: available,
			observation: contracts.RepositoryEvidenceResult{
				Scope: scope, Exchange: &exchange, GraphGeneration: &generation,
				TraceSelection: &contracts.TraceEndpointLookupResult{PinnedSelection: wrongSelection, Complete: true},
			},
			wantGap: true,
		},
		{
			name:    "unavailable graph returns an incomplete typed lookup",
			binding: unavailable,
			observation: contracts.RepositoryEvidenceResult{
				Scope: scope, Exchange: &exchange,
				TraceSelection: &contracts.TraceEndpointLookupResult{PinnedSelection: unavailable},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := roundTripRepositoryEvidence(t, contracts.RepositoryEvidenceCall{
				Scope: scope, Exchange: &exchange, UseCaseId: "UC09", TraceSelection: &tc.binding,
			}, func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
				return tc.observation, nil
			})
			if (len(got.Gaps) != 0) != tc.wantGap {
				t.Fatalf("UC09 result gaps = %v, want gap=%t", got.Gaps, tc.wantGap)
			}
			if tc.wantGap {
				if got.Exchange == nil || *got.Exchange != exchange || got.GraphGeneration != nil || got.TraceSelection != nil {
					t.Fatalf("invalid UC09 evidence was not reduced to a correlated gap: %#v", got)
				}
				return
			}
			if got.TraceSelection == nil || !reflect.DeepEqual(got.TraceSelection, tc.observation.TraceSelection) {
				t.Fatalf("current UC09 lookup = %#v, want typed evidence %#v", got.TraceSelection, tc.observation.TraceSelection)
			}
			if tc.binding.Graph.Generation != nil && (got.GraphGeneration == nil || *got.GraphGeneration != generation) {
				t.Fatalf("current UC09 generation = %v, want %q", got.GraphGeneration, generation)
			}
			if tc.binding.Graph.Unavailable != nil && got.GraphGeneration != nil {
				t.Fatalf("unavailable UC09 graph returned generation %q", *got.GraphGeneration)
			}
		})
	}
}

func TestRunRejectsUC09BindingAcrossProjects(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("e", 40)}
	model := contracts.BoundModelSelection{
		Scope:      contracts.EvidenceScope{ProjectId: "project-b", SnapshotId: strings.Repeat("f", 40)},
		ModelEntry: "model/system.sysml",
	}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-project", RequestId: "request-project"}
	generation := "graph-generation-e"
	binding := contracts.TraceEvidenceBinding{
		Model: model, Repository: scope,
		Graph:        contracts.TraceRepositoryGraphSelection{Generation: &generation},
		EndpointKind: contracts.EndpointKindFunctionEndpoint, SelectionKey: "selected-function",
	}
	providerCalled := false
	got := roundTripRepositoryEvidence(t, contracts.RepositoryEvidenceCall{
		Scope: scope, Exchange: &exchange, UseCaseId: "UC09", TraceSelection: &binding,
	}, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		providerCalled = true
		return contracts.RepositoryEvidenceResult{
			Scope: request.Scope, Exchange: request.Exchange, GraphGeneration: &generation,
			TraceSelection: &contracts.TraceEndpointLookupResult{PinnedSelection: *request.TraceSelection, Complete: true},
		}, nil
	})
	if providerCalled {
		t.Fatal("provider was called for a trace binding across projects")
	}
	if got.Scope != scope || got.Exchange == nil || *got.Exchange != exchange || len(got.Gaps) == 0 || got.TraceSelection != nil {
		t.Fatalf("cross-project UC09 binding result = %#v, want a correlated gap without typed evidence", got)
	}
}

func TestRunRejectsProviderMutationOfPinnedUC09Request(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("1", 40)}
	model := contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/system.sysml"}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-mutation", RequestId: "request-mutation"}
	originalGeneration := "graph-generation-current"
	providerGeneration := originalGeneration
	binding := contracts.TraceEvidenceBinding{
		Model: model, Repository: scope,
		Graph:        contracts.TraceRepositoryGraphSelection{Generation: &providerGeneration},
		EndpointKind: contracts.EndpointKindFunctionEndpoint, SelectionKey: "selected-function",
	}
	got := roundTripRepositoryEvidence(t, contracts.RepositoryEvidenceCall{
		Scope: scope, Exchange: &exchange, UseCaseId: "UC09", TraceSelection: &binding,
	}, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		*request.TraceSelection.Graph.Generation = "graph-generation-stale"
		return contracts.RepositoryEvidenceResult{
			Scope: request.Scope, Exchange: request.Exchange, GraphGeneration: request.TraceSelection.Graph.Generation,
			TraceSelection: &contracts.TraceEndpointLookupResult{PinnedSelection: *request.TraceSelection, Complete: true},
		}, nil
	})
	if got.Scope != scope || got.Exchange == nil || *got.Exchange != exchange || len(got.Gaps) == 0 || got.TraceSelection != nil || got.GraphGeneration != nil {
		t.Fatalf("mutated UC09 request result = %#v, want a gap against the original generation %q", got, originalGeneration)
	}
}

func TestRunCopiesReturnedUC09EvidenceAndGeneration(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("2", 40)}
	model := contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/system.sysml"}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-copy", RequestId: "request-copy"}
	originalGeneration := "graph-generation-current"
	providerGeneration := originalGeneration
	binding := contracts.TraceEvidenceBinding{
		Model: model, Repository: scope,
		Graph:        contracts.TraceRepositoryGraphSelection{Generation: &providerGeneration},
		EndpointKind: contracts.EndpointKindFunctionEndpoint, SelectionKey: "selected-function",
	}
	providerLookup := &contracts.TraceEndpointLookupResult{
		PinnedSelection: binding, EstablishedEndpointIds: modelvalue.List[string]{"function@src/current.go"},
		Complete: true, UniqueEndpointId: stringPointer("function@src/current.go"),
	}
	got := roundTripRepositoryEvidence(t, contracts.RepositoryEvidenceCall{
		Scope: scope, Exchange: &exchange, UseCaseId: "UC09", TraceSelection: &binding,
	}, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		providerLookup.PinnedSelection = *request.TraceSelection
		return contracts.RepositoryEvidenceResult{
			Scope: request.Scope, Exchange: request.Exchange, GraphGeneration: &providerGeneration,
			TraceSelection: providerLookup,
		}, nil
	})

	providerGeneration = "graph-generation-mutated"
	providerLookup.EstablishedEndpointIds[0] = "function@src/other.go"
	providerLookup.PinnedSelection.SelectionKey = "other-function"
	*providerLookup.UniqueEndpointId = "other-function"
	if got.GraphGeneration == nil || *got.GraphGeneration != originalGeneration || got.TraceSelection == nil ||
		got.TraceSelection.EstablishedEndpointIds[0] != "function@src/current.go" ||
		got.TraceSelection.PinnedSelection.SelectionKey != "selected-function" ||
		got.TraceSelection.UniqueEndpointId == nil || *got.TraceSelection.UniqueEndpointId != "function@src/current.go" {
		t.Fatalf("provider mutation changed returned UC09 evidence: %#v", got)
	}
}

func TestRunCopiesReturnedUC09LinkEvidenceAndGeneration(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("3", 40)}
	model := contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/system.sysml"}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-links", RequestId: "request-links"}
	originalGeneration := "graph-generation-links"
	providerGeneration := originalGeneration
	binding := contracts.TraceEvidenceBinding{
		Model: model, Repository: scope,
		Graph:        contracts.TraceRepositoryGraphSelection{Generation: &providerGeneration},
		EndpointKind: contracts.EndpointKindFunctionEndpoint, SelectionKey: "selected-function",
	}
	providerLinks := &contracts.TraceRepositoryLinkResult{
		ForEndpoint: contracts.TraceRepositoryLinkCall{PinnedSelection: binding, EndpointId: "function:save"},
		Links:       modelvalue.List[contracts.TraceLinkCandidate]{{FunctionId: "function:save", ActionId: "action:save"}},
	}
	call := contracts.RepositoryEvidenceCall{
		Scope: scope, Exchange: &exchange, UseCaseId: "UC09", TraceLinks: &providerLinks.ForEndpoint,
	}
	got := roundTripRepositoryEvidence(t, call, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		providerLinks.ForEndpoint = *request.TraceLinks
		return contracts.RepositoryEvidenceResult{
			Scope: request.Scope, Exchange: request.Exchange, GraphGeneration: &providerGeneration,
			TraceLinks: providerLinks,
		}, nil
	})

	providerGeneration = "graph-generation-mutated"
	providerLinks.Links[0].ActionId = "action:other"
	providerLinks.ForEndpoint.PinnedSelection.SelectionKey = "other-function"
	if got.GraphGeneration == nil || *got.GraphGeneration != originalGeneration || got.TraceLinks == nil ||
		got.TraceLinks.Links[0].ActionId != "action:save" ||
		got.TraceLinks.ForEndpoint.PinnedSelection.SelectionKey != "selected-function" {
		t.Fatalf("provider mutation changed returned UC09 link evidence: %#v", got)
	}
}

func TestRunRejectsUC09LinkEvidenceOutsideRequestedEndpointDirection(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("4", 40)}
	model := contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/system.sysml"}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-direction", RequestId: "request-direction"}
	generation := "graph-generation-direction"
	cases := []struct {
		name       string
		kind       contracts.EndpointKind
		endpointID string
		candidate  contracts.TraceLinkCandidate
	}{
		{
			name: "function lookup returns a link for another function",
			kind: contracts.EndpointKindFunctionEndpoint, endpointID: "function:save",
			candidate: contracts.TraceLinkCandidate{FunctionId: "function:other", ActionId: "action:save"},
		},
		{
			name: "action lookup returns a link for another action",
			kind: contracts.EndpointKindActionEndpoint, endpointID: "action:save",
			candidate: contracts.TraceLinkCandidate{FunctionId: "function:save", ActionId: "action:other"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			binding := contracts.TraceEvidenceBinding{
				Model: model, Repository: scope,
				Graph:        contracts.TraceRepositoryGraphSelection{Generation: &generation},
				EndpointKind: tc.kind, SelectionKey: "selected-endpoint",
			}
			linkCall := contracts.TraceRepositoryLinkCall{PinnedSelection: binding, EndpointId: tc.endpointID}
			got := roundTripRepositoryEvidence(t, contracts.RepositoryEvidenceCall{
				Scope: scope, Exchange: &exchange, UseCaseId: "UC09", TraceLinks: &linkCall,
			}, func(_ context.Context, request contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
				return contracts.RepositoryEvidenceResult{
					Scope: request.Scope, Exchange: request.Exchange, GraphGeneration: &generation,
					TraceLinks: &contracts.TraceRepositoryLinkResult{
						ForEndpoint: *request.TraceLinks,
						Links:       modelvalue.List[contracts.TraceLinkCandidate]{tc.candidate},
					},
				}, nil
			})
			if got.Scope != scope || got.Exchange == nil || *got.Exchange != exchange || len(got.Gaps) == 0 || got.TraceLinks != nil || got.GraphGeneration != nil {
				t.Fatalf("unrelated UC09 link result = %#v, want a correlated gap", got)
			}
		})
	}
}

func TestRunPreservesCorrelatedPartialRepositoryEvidence(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("b", 40)}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-12", RequestId: "request-12"}
	generation := "graph-current"
	want := contracts.RepositoryEvidenceResult{
		Scope: scope, Exchange: &exchange, GraphGeneration: &generation,
		Dependencies: &contracts.RepositoryEvidence{
			Elements:  modelvalue.List[string]{"established-a"},
			Relations: modelvalue.List[contracts.ImpactRelation]{{Identity: "relation-a", Origin: "established-a"}},
		},
		Gaps: modelvalue.List[string]{"path b was unavailable"},
	}

	got := roundTripRepositoryEvidence(t, contracts.RepositoryEvidenceCall{
		Scope: scope, Exchange: &exchange, UseCaseId: "UC12",
	}, func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		return want, nil
	})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("partial evidence result = %#v, want established evidence and its gap preserved: %#v", got, want)
	}
}

func TestRunReturnsCorrelatedGapWhenRepositoryObservationFails(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("c", 40)}
	exchange := contracts.EvidenceExchange{InvocationId: "invocation-13", RequestId: "request-13"}
	got := roundTripRepositoryEvidence(t, contracts.RepositoryEvidenceCall{
		Scope: scope, Exchange: &exchange, UseCaseId: "UC13",
	}, func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		return contracts.RepositoryEvidenceResult{}, errors.New("provider failed")
	})
	if got.Scope != scope || got.Exchange == nil || *got.Exchange != exchange || len(got.Gaps) == 0 {
		t.Fatalf("failed observation result = %#v, want a request-correlated gap", got)
	}
	if got.GraphGeneration != nil || len(got.EditTargets) != 0 || got.Dependencies != nil {
		t.Fatalf("failed observation retained provider evidence: %#v", got)
	}
}

func roundTripRepositoryEvidence(t *testing.T, call contracts.RepositoryEvidenceCall, observe func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error)) contracts.RepositoryEvidenceResult {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	requests := make(chan contracts.RepositoryEvidenceCall)
	results := make(chan contracts.RepositoryEvidenceResult)
	done := make(chan struct{})
	go func() {
		defer close(done)
		repositoryAdapter.Run(ctx, contracts.RepositoryEvidencePort{Request: requests, Result: results}, observe)
	}()
	select {
	case requests <- call:
	case <-time.After(time.Second):
		t.Fatal("adapter did not receive the typed repository request")
	}
	var result contracts.RepositoryEvidenceResult
	select {
	case result = <-results:
	case <-time.After(time.Second):
		t.Fatal("adapter did not return typed repository evidence")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("adapter did not stop after cancellation")
	}
	return result
}

func boolPointer(value bool) *bool {
	return &value
}

func stringPointer(value string) *string {
	return &value
}
