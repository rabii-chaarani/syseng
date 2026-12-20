package verification_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC05SourceGenerationOwnerProposesExactAgentReply(t *testing.T) {
	tests := []struct {
		name         string
		invocationID string
		operator     string
		expression   string
	}{
		{name: "and", invocationID: "owner-invocation-and", operator: "and", expression: "left && right"},
		{name: "or with the same invocation", invocationID: "owner-invocation-and", operator: "or", expression: "left || right"},
		{name: "and with a different invocation", invocationID: "owner-invocation-next", operator: "and", expression: "left && right"},
	}
	seenTargets := make(map[string]bool)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bound := uc05BoundSelection()
			dispatch := uc05Dispatch(test.invocationID, "Go", bound, nil)
			fingerprint := "observed-request"
			dispatch.Attempt = &sysengcontracts.AgentAttempt{
				Caller: dispatch.Caller, AttemptId: "host-attempt-different-from-invocation",
				ProfileId: "codex-profile", Operation: "syseng_generate_source", ActualRoute: "mcp",
				RequestFingerprint: &fingerprint,
			}
			ports := newUC05OwnerPorts()
			ports.dispatch <- dispatch
			allocator := &uc05ExchangeAllocator{invocationID: test.invocationID}
			done := startUC05Owner(t.Context(), ports, allocator)
			exchange := brokercontracts.EvidenceExchange{InvocationId: test.invocationID, RequestId: "trusted-request-1"}
			uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, exchange)
			ports.modelEvidence <- uc05ModelResult(bound, exchange, uc05LogicUnit(test.operator))
			if err := uc05Receive(t, done); err != nil {
				t.Fatalf("owner rejected the approved Go dispatch: %v", err)
			}
			staged := uc05Receive(t, ports.staged)
			reply := uc05TypedReply(t, staged)
			want := brokercontracts.SourceFile{
				Path:     "Logic/Gate.go",
				Contents: "package logic\n\nfunc Ready(left bool, right bool) bool {\n\treturn " + test.expression + "\n}\n",
			}
			if len(reply.Files) != 1 || reply.Files[0] != want || reply.Incomplete || len(reply.Blockers) != 0 {
				t.Fatalf("typed owner reply = %#v, want exact Go file %#v", reply, want)
			}
			assertUC05Publication(t, test.invocationID, staged)
			target := staged.Effects[0].Target
			if seenTargets[target] {
				t.Fatalf("publication target %q was reused across different bytes or a different invocation", target)
			}
			seenTargets[target] = true
		})
	}
}

func TestUC05SourceGenerationOwnerDoesNotStageCanceledAgentReply(t *testing.T) {
	bound := uc05BoundSelection()
	dispatch := uc05Dispatch("owner-invocation-canceled", "Go", bound, nil)
	dispatch.Attempt = &sysengcontracts.AgentAttempt{Caller: dispatch.Caller, AttemptId: "host-attempt-canceled"}
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := startUC05Owner(ctx, ports, allocator)
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "trusted-request-1"}
	uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, exchange)
	cancel()
	if err := uc05Receive(t, done); !errors.Is(err, context.Canceled) {
		t.Fatalf("owner returned %v after canceling its evidence wait", err)
	}
	select {
	case staged := <-ports.staged:
		t.Fatalf("owner staged a canceled result: %#v", staged)
	default:
	}
}

func assertUC05Publication(t *testing.T, invocationID string, staged *brokercontracts.StagedWorkflowResult) sysengcontracts.SourceGenerationReply {
	t.Helper()
	reply := uc05TypedReply(t, staged)
	if len(staged.Effects) != 1 {
		t.Fatalf("healthy typed UC05 reply staged %d publishReply proposals, want exactly one", len(staged.Effects))
	}
	replyJSON, err := json.Marshal(reply)
	if err != nil {
		t.Fatal(err)
	}
	canonical := fmt.Sprintf(`{"invocationId":%q,"reply":%s}`, invocationID, replyJSON)
	want := brokercontracts.StagedEffect{
		EffectId: "publishReply:" + invocationID,
		Kind:     brokercontracts.EffectKindPublishReply,
		Target:   fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(canonical))),
	}
	if staged.Effects[0] != want {
		t.Fatalf("owner proposed %#v, want %#v for the exact typed reply", staged.Effects[0], want)
	}
	return reply
}
