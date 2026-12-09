package verification_test

import (
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05SourceGenerationOwnerRejectsRustMainWithBehaviorGap(t *testing.T) {
	bound := uc05BoundSelection()
	dispatch := uc05Dispatch("rust-main-with-gap", "Rust", bound, nil)
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
	done := startUC05Owner(t.Context(), ports, allocator)

	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "trusted-request-1"}
	uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, exchange)
	main := brokercontracts.SourceGenerationUnit{
		QualifiedName: "SysengModel::Main",
		Declarations: []brokercontracts.SourceDeclaration{{
			QualifiedName: "SysengModel::Main::main",
			Kind:          "ActionDefinition",
		}},
		Gaps: []string{"ActionDefinition behavior is imperative and is not represented by a source expression"},
	}
	ports.modelEvidence <- uc05ModelResult(bound, exchange, main)

	err := uc05Receive(t, done)
	if err == nil || err.Error() != "UC05 Go emitter received target \"Rust\"" {
		t.Fatalf("unverified Rust entry = %v, want the existing routing refusal", err)
	}
	select {
	case staged := <-ports.staged:
		t.Fatalf("owner staged a reply for unverified Rust behavior: %#v", staged)
	default:
	}
}
