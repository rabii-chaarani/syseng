package verification_test

import (
	"slices"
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

	if err := uc05Receive(t, done); err != nil {
		t.Fatal(err)
	}
	reply := uc05Reply(t, uc05Receive(t, ports.staged))
	if len(reply.Files) != 0 || len(reply.ReturnedFiles) != 0 || reply.ReplyLanguage != nil ||
		!slices.Equal(reply.AffectedParts, []string{main.QualifiedName}) ||
		!slices.Contains(reply.UnresolvedDependencies, main.Gaps[0]) {
		t.Fatalf("unverified Rust entry returned an artifact or lost the gap: %#v", reply)
	}
}
