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

const (
	selectTestsTool = "syseng_select_tests"
	selectTestsArgs = `{"repository":{"snapshotKey":"snapshot-uc11"},"changedPaths":["src/🚀.go","src/a.go","src/🚀.go"]}`
)

func TestCallSelectTestsRequiresOptIn(t *testing.T) {
	dispatches := 0
	_, err := codexadapter.CallSelectTests(context.Background(), selectTestsTool, json.RawMessage(selectTestsArgs), &contracts.AgentAttempt{}, false,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.TestSelectionReply{}, nil
		})
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("CallSelectTests() error = %v, want disabled error", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
}

func TestCallSelectTestsDispatchesTypedRequestAndPreservesPartialReply(t *testing.T) {
	fingerprint := "observer-fingerprint"
	observed := contracts.AgentAttempt{
		Caller:             contracts.AuthenticatedCaller{PrincipalId: "codex-agent", ProjectId: "syseng-project", Role: contracts.CallerRoleAgent},
		ProfileId:          "codex-profile",
		AttemptId:          "attempt-11",
		Operation:          selectTestsTool,
		ActualRoute:        "mcp",
		RequestFingerprint: &fingerprint,
	}
	wantRequest := contracts.SelectTests{
		Repository:   contracts.SnapshotSelection{SnapshotKey: "snapshot-uc11"},
		ChangedPaths: modelvalue.List[string]{"src/🚀.go", "src/a.go", "src/🚀.go"},
	}
	wantReply := contracts.TestSelectionReply{
		TestsToUpdate: modelvalue.List[codeevidencecontracts.SelectedTest]{
			{TestId: "update-first", Bases: modelvalue.List[string]{"src/🚀.go", "src/a.go"}},
			{TestId: "update-second", Bases: modelvalue.List[string]{"src/a.go"}},
		},
		TestsToRun: modelvalue.List[codeevidencecontracts.SelectedTest]{
			{TestId: "run-only", Bases: modelvalue.List[string]{"src/🚀.go"}},
		},
		UnresolvedPaths: modelvalue.List[brokercontracts.ResolutionGap]{
			{Path: "src/missing.go", Reason: "repository evidence is incomplete"},
		},
		UpdateEvidenceGaps: modelvalue.List[brokercontracts.PathTestEvidence]{
			{Path: "src/a.go", UpdateLinks: modelvalue.List[brokercontracts.TestLink]{}, RunLinks: modelvalue.List[brokercontracts.TestLink]{}, UpdateGaps: modelvalue.List[string]{"update evidence pending"}, RunGaps: modelvalue.List[string]{}},
		},
		RunEvidenceGaps: modelvalue.List[brokercontracts.PathTestEvidence]{
			{Path: "src/🚀.go", UpdateLinks: modelvalue.List[brokercontracts.TestLink]{}, RunLinks: modelvalue.List[brokercontracts.TestLink]{}, UpdateGaps: modelvalue.List[string]{}, RunGaps: modelvalue.List[string]{"run evidence pending"}},
		},
		EstablishedEmptyUpdates: modelvalue.List[string]{"docs/only.md"},
		EstablishedEmptyRuns:    modelvalue.List[string]{"README.md"},
		UpdatesIncomplete:       true,
		RunsIncomplete:          false,
	}

	dispatches := 0
	result, err := codexadapter.CallSelectTests(context.Background(), selectTestsTool, json.RawMessage(selectTestsArgs), &observed, true,
		func(_ context.Context, got contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			if want := (contracts.AgentDispatch{Attempt: observed, Request: wantRequest}); !reflect.DeepEqual(got, want) {
				t.Errorf("dispatch = %#v, want unchanged observation and typed request %#v", got, want)
			}
			return wantReply, nil
		})
	if err != nil {
		t.Fatalf("CallSelectTests() error = %v", err)
	}
	if dispatches != 1 {
		t.Fatalf("dispatch count = %d, want 1", dispatches)
	}
	if !reflect.DeepEqual(result.StructuredContent, wantReply) {
		t.Fatalf("structured content = %#v, want independent partial reply %#v", result.StructuredContent, wantReply)
	}
	wantText, err := json.Marshal(wantReply)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Type != "text" || result.Content[0].Text != string(wantText) {
		t.Fatalf("content = %#v, want one text block containing %s", result.Content, wantText)
	}
}

func TestCallSelectTestsPreservesEmptySelections(t *testing.T) {
	const args = `{"repository":{"snapshotKey":"snapshot-uc11"},"changedPaths":[]}`
	want := contracts.TestSelectionReply{
		EstablishedEmptyUpdates: modelvalue.List[string]{"docs/only.md"},
		EstablishedEmptyRuns:    modelvalue.List[string]{"README.md"},
	}
	dispatches := 0
	result, err := codexadapter.CallSelectTests(context.Background(), selectTestsTool, json.RawMessage(args), &contracts.AgentAttempt{}, true,
		func(_ context.Context, got contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			if request, ok := got.Request.(contracts.SelectTests); !ok || len(request.ChangedPaths) != 0 {
				t.Errorf("dispatch request = %#v, want typed empty changedPaths", got.Request)
			}
			return want, nil
		})
	if err != nil || dispatches != 1 {
		t.Fatalf("CallSelectTests() error = %v, dispatches = %d", err, dispatches)
	}
	if !reflect.DeepEqual(result.StructuredContent, want) {
		t.Fatalf("structured content = %#v, want %#v", result.StructuredContent, want)
	}
	wantText, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Text != string(wantText) || !strings.Contains(result.Content[0].Text, `"testsToUpdate":[]`) {
		t.Fatalf("content = %#v, want named empty arrays in %s", result.Content, wantText)
	}
}

func TestCallSelectTestsRejectsInvalidInputsBeforeDispatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		tool string
		args string
	}{
		{name: "malformed JSON", tool: selectTestsTool, args: `{"repository":`},
		{name: "duplicate field", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap"},"changedPaths":[],"changedPaths":[]}`},
		{name: "unknown field", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap"},"changedPaths":[],"paths":[]}`},
		{name: "noncanonical field", tool: selectTestsTool, args: `{"Repository":{"snapshotKey":"snap"},"changedPaths":[]}`},
		{name: "missing repository", tool: selectTestsTool, args: `{"changedPaths":[]}`},
		{name: "null repository", tool: selectTestsTool, args: `{"repository":null,"changedPaths":[]}`},
		{name: "duplicate snapshot key", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap","snapshotKey":"other"},"changedPaths":[]}`},
		{name: "missing snapshot key", tool: selectTestsTool, args: `{"repository":{},"changedPaths":[]}`},
		{name: "empty snapshot key", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"  "},"changedPaths":[]}`},
		{name: "unknown nested field", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap","extra":"value"},"changedPaths":[]}`},
		{name: "missing changed paths", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap"}}`},
		{name: "null changed paths", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap"},"changedPaths":null}`},
		{name: "null changed path element", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap"},"changedPaths":[null]}`},
		{name: "non-array changed paths", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap"},"changedPaths":{}}`},
		{name: "unpaired surrogate", tool: selectTestsTool, args: `{"repository":{"snapshotKey":"snap"},"changedPaths":["src/\uD800.go"]}`},
		{name: "unsupported tool", tool: "syseng_unknown", args: selectTestsArgs},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dispatches := 0
			_, err := codexadapter.CallSelectTests(context.Background(), tc.tool, json.RawMessage(tc.args), &contracts.AgentAttempt{}, true,
				func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					dispatches++
					return contracts.TestSelectionReply{}, nil
				})
			if err == nil {
				t.Fatal("CallSelectTests() error = nil, want rejection")
			}
			if dispatches != 0 {
				t.Fatalf("dispatch count = %d, want 0", dispatches)
			}
		})
	}
}

func TestCallSelectTestsRejectsPreCanceledContextBeforeDispatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dispatches := 0
	_, err := codexadapter.CallSelectTests(ctx, selectTestsTool, json.RawMessage(selectTestsArgs), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.TestSelectionReply{}, nil
		})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CallSelectTests() error = %v, want context.Canceled", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
}

func TestCallSelectTestsRejectsWrongReplyType(t *testing.T) {
	_, err := codexadapter.CallSelectTests(context.Background(), selectTestsTool, json.RawMessage(selectTestsArgs), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			return contracts.ScaffoldReply{}, nil
		})
	if err == nil || !strings.Contains(err.Error(), "TestSelectionReply") {
		t.Fatalf("CallSelectTests() error = %v, want TestSelectionReply type error", err)
	}
}
