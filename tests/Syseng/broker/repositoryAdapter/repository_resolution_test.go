package repositoryAdapter_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestRunWithSelectionResolverReturnsConfiguredScopeAndExchange(t *testing.T) {
	key := "release:current"
	caller := sysengcontracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-a", Role: sysengcontracts.CallerRoleAgent}
	scope := contracts.EvidenceScope{ProjectId: caller.ProjectId, SnapshotId: strings.Repeat("b", 40)}
	call := &contracts.RepositorySelectionResolutionCall{
		Exchange:    contracts.EvidenceExchange{InvocationId: "invocation-1", RequestId: "request-1"},
		Caller:      caller,
		SnapshotKey: key,
	}
	manifest := map[string]contracts.EvidenceScope{key: scope}
	seen := make(chan contracts.RepositorySelectionResolutionCall, 1)
	resolver := func(_ context.Context, request contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
		seen <- request
		resolved, ok := manifest[request.SnapshotKey]
		if !ok || request.Caller.ProjectId != resolved.ProjectId {
			return contracts.EvidenceScope{}, errors.New("selection is not configured for this project")
		}
		return resolved, nil
	}

	got := roundTripSelection(t, call, func(ctx context.Context, port contracts.RepositoryEvidencePort) {
		repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, resolver)
	})
	if request := <-seen; request != *call {
		t.Fatalf("resolver request = %#v, want exact typed call %#v", request, *call)
	}
	if got == nil || got.Exchange != call.Exchange || got.Blocker != nil || got.Scope == nil || *got.Scope != scope {
		t.Fatalf("resolved selection = %#v, want exchange-preserving configured scope %#v", got, scope)
	}
}

func TestRunBlocksUnverifiedSelectionsAndPreservesExchange(t *testing.T) {
	validCall := func() *contracts.RepositorySelectionResolutionCall {
		return &contracts.RepositorySelectionResolutionCall{
			Exchange:    contracts.EvidenceExchange{InvocationId: "invocation-2", RequestId: "request-2"},
			Caller:      sysengcontracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-a", Role: sysengcontracts.CallerRoleAgent},
			SnapshotKey: "branch:main",
		}
	}
	projectB := contracts.EvidenceScope{ProjectId: "project-b", SnapshotId: strings.Repeat("c", 40)}
	cases := []struct {
		name string
		call *contracts.RepositorySelectionResolutionCall
		run  func(context.Context, contracts.RepositoryEvidencePort)
	}{
		{
			name: "resolver unavailable",
			call: validCall(),
			run: func(ctx context.Context, port contracts.RepositoryEvidencePort) {
				repositoryAdapter.Run(ctx, port, nil)
			},
		},
		{
			name: "unknown mutable key",
			call: validCall(),
			run: func(ctx context.Context, port contracts.RepositoryEvidencePort) {
				repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, func(context.Context, contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
					return contracts.EvidenceScope{}, errors.New("key is not in the immutable manifest")
				})
			},
		},
		{
			name: "resolver returns another project",
			call: validCall(),
			run: func(ctx context.Context, port contracts.RepositoryEvidencePort) {
				repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, func(context.Context, contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
					return projectB, nil
				})
			},
		},
		{
			name: "resolver returns no immutable identity",
			call: validCall(),
			run: func(ctx context.Context, port contracts.RepositoryEvidencePort) {
				repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, func(context.Context, contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
					return contracts.EvidenceScope{ProjectId: "project-a"}, nil
				})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := roundTripSelection(t, tc.call, tc.run)
			if got == nil || got.Exchange != tc.call.Exchange || got.Blocker == nil || strings.TrimSpace(*got.Blocker) == "" || got.Scope != nil {
				t.Fatalf("unverified selection result = %#v, want exchange-preserving blocker", got)
			}
		})
	}
}

func TestRunWithSelectionResolverRejectsInvalidCaller(t *testing.T) {
	call := &contracts.RepositorySelectionResolutionCall{
		Exchange:    contracts.EvidenceExchange{InvocationId: "invocation-3", RequestId: "request-3"},
		Caller:      sysengcontracts.AuthenticatedCaller{ProjectId: "project-a", Role: sysengcontracts.CallerRoleAgent},
		SnapshotKey: "release:current",
	}
	called := make(chan struct{}, 1)
	got := roundTripSelection(t, call, func(ctx context.Context, port contracts.RepositoryEvidencePort) {
		repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, func(context.Context, contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
			called <- struct{}{}
			return contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: strings.Repeat("d", 40)}, nil
		})
	})
	if got == nil || got.Exchange != call.Exchange || got.Blocker == nil || got.Scope != nil {
		t.Fatalf("invalid caller result = %#v, want exchange-preserving blocker", got)
	}
	select {
	case <-called:
		t.Fatal("resolver was called for an invalid caller")
	default:
	}
}

func TestRunWithSelectionResolverBlocksNilCall(t *testing.T) {
	called := make(chan struct{}, 1)
	got := roundTripSelection(t, nil, func(ctx context.Context, port contracts.RepositoryEvidencePort) {
		repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, func(context.Context, contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
			called <- struct{}{}
			return contracts.EvidenceScope{}, nil
		})
	})
	if got == nil || got.Blocker == nil || got.Scope != nil {
		t.Fatalf("nil selection result = %#v, want blocker", got)
	}
	select {
	case <-called:
		t.Fatal("resolver was called for a nil selection")
	default:
	}
}

func TestRunWithSelectionResolverRequiresAnExchange(t *testing.T) {
	for _, exchange := range []contracts.EvidenceExchange{
		{InvocationId: "invocation"}, {RequestId: "request"},
	} {
		call := &contracts.RepositorySelectionResolutionCall{
			Exchange:    exchange,
			Caller:      sysengcontracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-a", Role: sysengcontracts.CallerRoleAgent},
			SnapshotKey: "selected-snapshot",
		}
		called := make(chan struct{}, 1)
		got := roundTripSelection(t, call, func(ctx context.Context, port contracts.RepositoryEvidencePort) {
			repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, func(context.Context, contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
				called <- struct{}{}
				return contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: "immutable"}, nil
			})
		})
		if got == nil || got.Exchange != exchange || got.Blocker == nil || got.Scope != nil || len(called) != 0 {
			t.Fatalf("incomplete exchange result = %#v, want a blocker before resolution", got)
		}
	}
}

func TestRunKeepsServingEvidenceAfterSelectionLaneCloses(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	resolveRequests := make(chan *contracts.RepositorySelectionResolutionCall)
	close(resolveRequests)
	requests := make(chan contracts.RepositoryEvidenceCall)
	results := make(chan contracts.RepositoryEvidenceResult)
	done := make(chan struct{})
	scope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: "immutable"}
	go func() {
		defer close(done)
		repositoryAdapter.Run(ctx, contracts.RepositoryEvidencePort{
			ResolveSelection: resolveRequests, ResolvedSelection: make(chan *contracts.RepositorySelectionResolutionResult),
			Request: requests, Result: results,
		}, func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
			generation := "graph-current"
			return contracts.RepositoryEvidenceResult{Scope: scope, GraphGeneration: &generation}, nil
		})
	}()
	for range 4 {
		select {
		case requests <- contracts.RepositoryEvidenceCall{Scope: scope}:
		case <-done:
			t.Fatal("the closed selection lane stopped the evidence service")
		case <-ctx.Done():
			t.Fatal("the evidence request was not accepted")
		}
		select {
		case result := <-results:
			if result.Scope != scope || result.GraphGeneration == nil || *result.GraphGeneration != "graph-current" {
				t.Fatalf("evidence result = %#v, want established scope and graph", result)
			}
		case <-done:
			t.Fatal("the evidence service exited before its reply")
		case <-ctx.Done():
			t.Fatal("the evidence reply was not delivered")
		}
	}
}

func TestRunWithSelectionResolverStopsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	requests := make(chan *contracts.RepositorySelectionResolutionCall)
	results := make(chan *contracts.RepositorySelectionResolutionResult)
	done := make(chan struct{})
	resolverStarted := make(chan struct{})
	go func() {
		defer close(done)
		repositoryAdapter.RunWithSelectionResolver(ctx, contracts.RepositoryEvidencePort{
			ResolveSelection:  requests,
			ResolvedSelection: results,
		}, nil, func(ctx context.Context, _ contracts.RepositorySelectionResolutionCall) (contracts.EvidenceScope, error) {
			close(resolverStarted)
			<-ctx.Done()
			return contracts.EvidenceScope{}, ctx.Err()
		})
	}()
	call := &contracts.RepositorySelectionResolutionCall{
		Exchange:    contracts.EvidenceExchange{InvocationId: "invocation", RequestId: "request"},
		Caller:      sysengcontracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-a", Role: sysengcontracts.CallerRoleAgent},
		SnapshotKey: "selected-snapshot",
	}
	select {
	case requests <- call:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("adapter did not receive the typed selection")
	}
	select {
	case <-resolverStarted:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("trusted resolver did not start")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("adapter did not stop after cancellation")
	}
}

func roundTripSelection(t *testing.T, call *contracts.RepositorySelectionResolutionCall, run func(context.Context, contracts.RepositoryEvidencePort)) *contracts.RepositorySelectionResolutionResult {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	requests := make(chan *contracts.RepositorySelectionResolutionCall)
	results := make(chan *contracts.RepositorySelectionResolutionResult)
	done := make(chan struct{})
	go func() {
		defer close(done)
		run(ctx, contracts.RepositoryEvidencePort{ResolveSelection: requests, ResolvedSelection: results})
	}()
	select {
	case requests <- call:
	case <-time.After(time.Second):
		t.Fatal("adapter did not receive the typed selection")
	}
	var got *contracts.RepositorySelectionResolutionResult
	select {
	case got = <-results:
	case <-time.After(time.Second):
		t.Fatal("adapter did not return the typed selection result")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("adapter did not stop after cancellation")
	}
	return got
}
