package verification_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	generation "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func wireSend[T any](t *testing.T, ctx context.Context, ch chan<- T, value T) {
	t.Helper()
	select {
	case ch <- value:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func wireEvidence(t *testing.T, ctx context.Context, peer ports.WorkflowDispatchPortPeer, id string) {
	bound := uc05BoundSelection()
	wireSend(t, ctx, peer.Dispatch, uc05Dispatch(id, "Go", bound, &bound.Scope))
	first := ports.EvidenceExchange{InvocationId: id, RequestId: "trusted-request-1"}
	uc05AssertModelRequest(t, uc05Receive(t, peer.ModelRequest), bound, first)
	wireSend(t, ctx, peer.ModelEvidence, uc05ModelResult(bound, first, uc05LogicUnit("and"), uc05ClientUnit()))
	remaining := map[string]bool{"Client": true, "Logic": true}
	for _, key := range []string{"trusted-request-2", "trusted-request-3"} {
		req := uc05Receive(t, peer.RepositoryRequest)
		next := ports.EvidenceExchange{InvocationId: id, RequestId: key}
		if req == nil || req.Exchange == nil || *req.Exchange != next || req.Scope != bound.Scope || req.UseCaseId != "UC05" ||
			req.GoPackageDirectory == nil || !remaining[*req.GoPackageDirectory] || req.RelatedModel == nil || *req.RelatedModel != bound {
			t.Fatalf("uncorrelated module request: %#v", req)
		}
		dir := *req.GoPackageDirectory
		delete(remaining, dir)
		wireSend(t, ctx, peer.RepositoryEvidence, uc05ModuleResult(bound.Scope, next, dir))
	}
}

func TestGenerationOperations(t *testing.T) {
	for _, id := range []string{"wire-A", "wire-B"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			allocator := &uc05ExchangeAllocator{invocationID: id}
			err := broker.WithGenerationOperations(ctx, func(ctx context.Context, peer ports.WorkflowDispatchPortPeer) error {
				wireEvidence(t, ctx, peer, id)
				reply := uc05Reply(t, uc05Receive(t, peer.Staged))
				if reply.Incomplete || len(reply.Blockers) != 0 || len(reply.Files) != 2 || reply.Files[0].Path != "Client/Use.go" ||
					reply.Files[0].Contents != "package client\n\nimport \"example.test/project/Logic\"\n\nfunc Run(left bool, right bool) bool {\n\treturn logic.Ready(left, right)\n}\n" ||
					reply.Files[1].Path != "Logic/Gate.go" ||
					reply.Files[1].Contents != "package logic\n\nfunc Ready(left bool, right bool) bool {\n\treturn left && right\n}\n" {
					t.Fatalf("unexpected source response: %#v", reply)
				}
				return nil
			}, func(ctx context.Context, port ports.WorkflowDispatchPort) error {
				return generation.RunSourceGenerationOwner(ctx, port, allocator.allocate)
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGenerationOperationsFailure(t *testing.T) {
	fault := errors.New("peer refused")
	for _, ownerFails := range []bool{true, false} {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		err := broker.WithGenerationOperations(ctx, func(ctx context.Context, p ports.WorkflowDispatchPortPeer) error {
			if !ownerFails {
				return fault
			}
			select {
			case <-p.Staged:
				return errors.New("unexpected stage")
			case <-ctx.Done():
				return ctx.Err()
			}
		}, func(ctx context.Context, p ports.WorkflowDispatchPort) error {
			if ownerFails {
				return fault
			}
			<-ctx.Done()
			return ctx.Err()
		})
		expired := ctx.Err()
		cancel()
		if expired != nil || !errors.Is(err, fault) || !errors.Is(err, context.Canceled) {
			t.Fatalf("peer failure %v, deadline %v", err, expired)
		}
	}
}

func TestGenerationOperationsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := broker.WithGenerationOperations(ctx, func(context.Context, ports.WorkflowDispatchPortPeer) error {
		t.Error("cancelled gateway ran")
		return nil
	}, func(context.Context, ports.WorkflowDispatchPort) error {
		t.Error("cancelled owner ran")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestGenerationOperationsStageIdentity(t *testing.T) {
	var prior chan<- ports.WorkflowDispatch
	for _, id := range []string{"attempt-one", "attempt-two"} {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		dispatch, _ := uc05SelectionReadFailureDispatch(id, "Go")
		allocator := &uc05ExchangeAllocator{invocationID: id}
		err := broker.WithGenerationOperations(ctx, func(ctx context.Context, p ports.WorkflowDispatchPortPeer) error {
			if p.Dispatch == prior {
				t.Fatal("reused dispatch lane")
			}
			prior = p.Dispatch
			wireSend(t, ctx, p.Dispatch, dispatch)
			reply := assertUC05Publication(t, id, uc05Receive(t, p.Staged))
			if len(reply.Files) != 0 || len(reply.Blockers) != 1 || reply.Blockers[0] != "unreadable model" {
				t.Fatal(reply)
			}
			return nil
		}, func(ctx context.Context, p ports.WorkflowDispatchPort) error {
			return generation.RunSourceGenerationOwner(ctx, p, allocator.allocate)
		})
		if err != nil || len(allocator.issued) != 0 {
			t.Fatalf("selection failure: %v, exchanges %v", err, allocator.issued)
		}
	}
}
