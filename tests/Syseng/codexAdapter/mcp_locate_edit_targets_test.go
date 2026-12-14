package codexAdapter_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	codeevidencecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const locateEditTargetsTool = "syseng_locate_edit_targets"

func TestCallLocateEditTargetsRequiresOptIn(t *testing.T) {
	dispatches := 0
	_, err := codexadapter.CallLocateEditTargets(context.Background(), locateEditTargetsTool,
		json.RawMessage(`{"repository":{"snapshotKey":"snapshot-uc13"},"intent":{"requiredRoles":[],"openQuestions":[]}}`),
		&contracts.AgentAttempt{}, false,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.EditLocationReply{}, nil
		})
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("CallLocateEditTargets() error = %v, want disabled error", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
}

func TestCallLocateEditTargetsDispatchesTypedRequestAndPreservesReplies(t *testing.T) {
	cases := []struct {
		name    string
		args    string
		request contracts.LocateEditTargets
		reply   contracts.EditLocationReply
	}{
		{
			name: "partial target with unresolved role",
			args: `{"repository":{"snapshotKey":"snapshot-uc13"},"intent":{"requiredRoles":["writer","renderer"],"openQuestions":["which output format?"]}}`,
			request: contracts.LocateEditTargets{
				Repository: contracts.SnapshotSelection{SnapshotKey: "snapshot-uc13"},
				Intent: codeevidencecontracts.EditIntent{
					RequiredRoles: modelvalue.List[string]{"writer", "renderer"},
					OpenQuestions: modelvalue.List[string]{"which output format?"},
				},
			},
			reply: contracts.EditLocationReply{
				Complete: false,
				Targets: modelvalue.List[brokercontracts.EditEvidence]{
					{EditRole: "writer", QualifiedName: "core::parse", Location: "src/core.go:12", Relevance: "change syntax normalization"},
				},
				Gaps: modelvalue.List[string]{"renderer"},
			},
		},
		{
			name: "complete exact targets with ordered duplicate roles and empty questions",
			args: `{"repository":{"snapshotKey":"snapshot-uc13-moved"},"intent":{"requiredRoles":["renderer","writer","renderer"],"openQuestions":[]}}`,
			request: contracts.LocateEditTargets{
				Repository: contracts.SnapshotSelection{SnapshotKey: "snapshot-uc13-moved"},
				Intent: codeevidencecontracts.EditIntent{
					RequiredRoles: modelvalue.List[string]{"renderer", "writer", "renderer"},
					OpenQuestions: modelvalue.List[string]{},
				},
			},
			reply: contracts.EditLocationReply{
				Complete: true,
				Targets: modelvalue.List[brokercontracts.EditEvidence]{
					{EditRole: "renderer", QualifiedName: "text::render", Location: "src/text.go:3", Relevance: "render the new syntax"},
					{EditRole: "writer", QualifiedName: "core::parse", Location: "src/new.go:40", Relevance: "change syntax normalization"},
				},
				Gaps: modelvalue.List[string]{},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			observed := contracts.AgentAttempt{Operation: locateEditTargetsTool, ActualRoute: "mcp"}
			dispatches := 0
			result, err := codexadapter.CallLocateEditTargets(context.Background(), locateEditTargetsTool,
				json.RawMessage(tc.args), &observed, true,
				func(_ context.Context, got contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					dispatches++
					if want := (contracts.AgentDispatch{Attempt: observed, Request: tc.request}); !reflect.DeepEqual(got, want) {
						t.Errorf("dispatch = %#v, want unchanged observation and typed request %#v", got, want)
					}
					return tc.reply, nil
				})
			if err != nil {
				t.Fatalf("CallLocateEditTargets() error = %v", err)
			}
			if dispatches != 1 {
				t.Fatalf("dispatch count = %d, want 1", dispatches)
			}
			if !reflect.DeepEqual(result.StructuredContent, tc.reply) {
				t.Fatalf("structured content = %#v, want %#v", result.StructuredContent, tc.reply)
			}
			wantText, err := json.Marshal(tc.reply)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Content) != 1 || result.Content[0].Type != "text" || result.Content[0].Text != string(wantText) {
				t.Fatalf("content = %#v, want one text block containing %s", result.Content, wantText)
			}
		})
	}
}

func TestCallLocateEditTargetsRejectsInvalidInputsBeforeDispatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		tool string
		args string
	}{
		{name: "malformed JSON", tool: locateEditTargetsTool, args: `{"repository":`},
		{name: "multiple JSON values", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":[]}} {}`},
		{name: "duplicate top field", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":[]},"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{name: "unknown top field", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":[]},"extra":true}`},
		{name: "noncanonical top field", tool: locateEditTargetsTool, args: `{"Repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{name: "missing repository", tool: locateEditTargetsTool, args: `{"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{name: "null repository", tool: locateEditTargetsTool, args: `{"repository":null,"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{name: "missing snapshot key", tool: locateEditTargetsTool, args: `{"repository":{},"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{name: "blank snapshot key", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"  "},"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{name: "unknown repository field", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap","other":"x"},"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{name: "duplicate nested repository field", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap","snapshotKey":"other"},"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{name: "missing intent", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"}}`},
		{name: "null intent", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":null}`},
		{name: "unknown intent field", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":[],"other":"x"}}`},
		{name: "missing required roles", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"openQuestions":[]}}`},
		{name: "null required roles", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":null,"openQuestions":[]}}`},
		{name: "non-array required roles", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":"writer","openQuestions":[]}}`},
		{name: "null required role element", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[null],"openQuestions":[]}}`},
		{name: "missing open questions", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[]}}`},
		{name: "null open questions", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":null}}`},
		{name: "non-array open questions", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":"what?"}}`},
		{name: "null open question element", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":[null]}}`},
		{name: "unpaired surrogate", tool: locateEditTargetsTool, args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":["\uD800"]}}`},
		{name: "unsupported tool", tool: "syseng_unknown", args: `{"repository":{"snapshotKey":"snap"},"intent":{"requiredRoles":[],"openQuestions":[]}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dispatches := 0
			_, err := codexadapter.CallLocateEditTargets(context.Background(), tc.tool,
				json.RawMessage(tc.args), &contracts.AgentAttempt{}, true,
				func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					dispatches++
					return contracts.EditLocationReply{}, nil
				})
			if err == nil {
				t.Fatal("CallLocateEditTargets() error = nil, want rejection")
			}
			if dispatches != 0 {
				t.Fatalf("dispatch count = %d, want 0", dispatches)
			}
		})
	}
}

func TestCallLocateEditTargetsRejectsCancellationAndDispatchErrors(t *testing.T) {
	const args = `{"repository":{"snapshotKey":"snapshot-uc13"},"intent":{"requiredRoles":[],"openQuestions":[]}}`
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dispatches := 0
	_, err := codexadapter.CallLocateEditTargets(ctx, locateEditTargetsTool, json.RawMessage(args), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.EditLocationReply{}, nil
		})
	if !errors.Is(err, context.Canceled) || dispatches != 0 {
		t.Fatalf("pre-canceled call error = %v, dispatches = %d, want context.Canceled and no dispatch", err, dispatches)
	}

	dispatchErr := errors.New("workflow unavailable")
	_, err = codexadapter.CallLocateEditTargets(context.Background(), locateEditTargetsTool, json.RawMessage(args), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			return nil, dispatchErr
		})
	if !errors.Is(err, dispatchErr) {
		t.Fatalf("dispatch error = %v, want wrapped workflow error", err)
	}
}

func TestCallLocateEditTargetsRejectsWrongReplyType(t *testing.T) {
	const args = `{"repository":{"snapshotKey":"snapshot-uc13"},"intent":{"requiredRoles":[],"openQuestions":[]}}`
	_, err := codexadapter.CallLocateEditTargets(context.Background(), locateEditTargetsTool, json.RawMessage(args), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			return contracts.TestSelectionReply{}, nil
		})
	if err == nil || !strings.Contains(err.Error(), "EditLocationReply") {
		t.Fatalf("CallLocateEditTargets() error = %v, want EditLocationReply type error", err)
	}
}
