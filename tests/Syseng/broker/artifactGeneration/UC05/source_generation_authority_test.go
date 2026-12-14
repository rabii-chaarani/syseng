package verification_test

import (
	"context"
	"testing"
	"time"

	artifactgeneration "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05SourceGenerationOwnerRejectsReusedExchange(t *testing.T) {
	bound := uc05BoundSelection()
	dispatch := uc05Dispatch("reused-exchange", "Go", bound, &bound.Scope)
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	reused := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "reused"}
	done := make(chan error, 1)
	go func() {
		done <- artifactgeneration.RunSourceGenerationOwner(t.Context(), ports.port, func() (brokercontracts.EvidenceExchange, error) {
			return reused, nil
		})
	}()
	uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, reused)
	ports.modelEvidence <- uc05ModelResult(bound, reused, uc05LogicUnit("and"), uc05ClientUnit())
	if err := uc05Receive(t, done); err == nil {
		t.Fatal("owner accepted a reused exchange")
	}
	select {
	case request := <-ports.repositoryRequest:
		t.Fatalf("owner issued repository call under reused exchange: %#v", request)
	case result := <-ports.staged:
		t.Fatalf("owner staged output after losing exchange authority: %#v", result)
	default:
	}
}

func TestUC05SourceGenerationOwnerRejectsWrongModuleDirectory(t *testing.T) {
	bound := uc05BoundSelection()
	dispatch := uc05Dispatch("wrong-module-directory", "Go", bound, &bound.Scope)
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := startUC05Owner(ctx, ports, allocator)
	check := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "trusted-request-1"}
	uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, check)
	ports.modelEvidence <- uc05ModelResult(bound, check, uc05LogicUnit("and"), uc05ClientUnit())
	request := uc05Receive(t, ports.repositoryRequest)
	ports.repositoryEvidence <- uc05ModuleResult(bound.Scope, *request.Exchange, "Unrelated")
	if err := uc05Receive(t, done); err == nil {
		t.Fatal("owner accepted module authority for a different package")
	}
	select {
	case result := <-ports.staged:
		t.Fatalf("owner staged output for mismatched module authority: %#v", result)
	default:
	}
}

func TestUC05SourceGenerationOwnerRejectsNonEnclosingModuleRoot(t *testing.T) {
	bound := uc05BoundSelection()
	dispatch := uc05Dispatch("non-enclosing-module", "Go", bound, &bound.Scope)
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	done := startUC05Owner(ctx, ports, allocator)
	check := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "trusted-request-1"}
	uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, check)
	ports.modelEvidence <- uc05ModelResult(bound, check, uc05LogicUnit("and"), uc05ClientUnit())

	request := uc05Receive(t, ports.repositoryRequest)
	wrong := uc05ModuleResult(bound.Scope, *request.Exchange, *request.GoPackageDirectory)
	root := "Unrelated"
	wrong.GoModule.Root = &root
	ports.repositoryEvidence <- wrong
	select {
	case err := <-done:
		if err == nil || ctx.Err() != nil {
			t.Fatalf("owner did not refuse the invalid module root: %v", err)
		}
	case next := <-ports.repositoryRequest:
		t.Fatalf("owner continued after a non-enclosing module root: %#v", next)
	}
	select {
	case result := <-ports.staged:
		t.Fatalf("owner staged output for a non-enclosing module root: %#v", result)
	default:
	}
}
