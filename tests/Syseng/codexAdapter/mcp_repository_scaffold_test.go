package codexAdapter_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	artifactcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const (
	repositoryScaffoldTool = "syseng_repository_scaffold"
	repositoryScaffoldArgs = `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"d28e37ec2afc03e2bd9687bf43c72b9e2aa1548dd227cd3221685d714e98b969"}}`
)

func TestCallRepositoryScaffoldRequiresOptIn(t *testing.T) {
	dispatches := 0
	_, err := codexadapter.CallRepositoryScaffold(context.Background(), repositoryScaffoldTool, json.RawMessage(repositoryScaffoldArgs), &contracts.AgentAttempt{}, false,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.ScaffoldReply{}, nil
		})
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("CallRepositoryScaffold() error = %v, want disabled error", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
}

func TestCallRepositoryScaffoldVCUC0401ReturnsEmptyScaffold(t *testing.T) {
	fingerprint := "observer-fingerprint"
	observed := contracts.AgentAttempt{
		Caller:             contracts.AuthenticatedCaller{PrincipalId: "codex-agent", ProjectId: "syseng-project", Role: contracts.CallerRoleAgent},
		ProfileId:          "codex-profile",
		AttemptId:          "attempt-04",
		Operation:          repositoryScaffoldTool,
		ActualRoute:        "mcp",
		RequestFingerprint: &fingerprint,
	}
	wantRequest := contracts.GenerateScaffold{Model: contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "d28e37ec2afc03e2bd9687bf43c72b9e2aa1548dd227cd3221685d714e98b969"}}
	wantReply := contracts.ScaffoldReply{Scaffold: &artifactcontracts.RepositoryScaffold{Directories: modelvalue.List[artifactcontracts.DirectoryPlacement]{}}}
	dispatches := 0
	result, err := codexadapter.CallRepositoryScaffold(context.Background(), repositoryScaffoldTool, json.RawMessage(repositoryScaffoldArgs), &observed, true,
		func(_ context.Context, got contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			if want := (contracts.AgentDispatch{Attempt: observed, Request: wantRequest}); !reflect.DeepEqual(got, want) {
				t.Errorf("dispatch = %#v, want unchanged observation and typed request %#v", got, want)
			}
			return wantReply, nil
		})
	if err != nil {
		t.Fatalf("CallRepositoryScaffold() error = %v", err)
	}
	if dispatches != 1 {
		t.Fatalf("dispatch count = %d, want 1", dispatches)
	}
	if !reflect.DeepEqual(result.StructuredContent, wantReply) {
		t.Fatalf("structured content = %#v, want typed empty scaffold %#v", result.StructuredContent, wantReply)
	}
	wantText, err := json.Marshal(wantReply)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Type != "text" || result.Content[0].Text != string(wantText) {
		t.Fatalf("content = %#v, want one text block containing %s", result.Content, wantText)
	}
}

func TestCallRepositoryScaffoldVCUC0402ReturnsModeledBlocker(t *testing.T) {
	blocker := "model cannot be read"
	want := contracts.ScaffoldReply{Blocker: &blocker}
	result, err := codexadapter.CallRepositoryScaffold(context.Background(), repositoryScaffoldTool, json.RawMessage(repositoryScaffoldArgs), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) { return want, nil })
	if err != nil {
		t.Fatalf("CallRepositoryScaffold() error = %v", err)
	}
	if !reflect.DeepEqual(result.StructuredContent, want) {
		t.Fatalf("structured content = %#v, want blocker %#v", result.StructuredContent, want)
	}
	wantText, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Text != string(wantText) {
		t.Fatalf("content = %#v, want blocker text %s", result.Content, wantText)
	}
}

func TestCallRepositoryScaffoldRejectsInvalidInputsBeforeDispatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		tool string
		args string
	}{
		{name: "malformed JSON", tool: repositoryScaffoldTool, args: `{"model":`},
		{name: "duplicate model", tool: repositoryScaffoldTool, args: `{"model":{},"model":{}}`},
		{name: "unsupported field", tool: repositoryScaffoldTool, args: strings.TrimSuffix(repositoryScaffoldArgs, "}") + `,"selection":"McpAdapter"}`},
		{name: "noncanonical field", tool: repositoryScaffoldTool, args: strings.Replace(repositoryScaffoldArgs, `"model"`, `"Model"`, 1)},
		{name: "unsupported nested field", tool: repositoryScaffoldTool, args: strings.Replace(repositoryScaffoldArgs, `"snapshotKey"`, `"snapshotKey","extra":"value"`, 1)},
		{name: "missing model entry", tool: repositoryScaffoldTool, args: `{"model":{"snapshotKey":"snapshot"}}`},
		{name: "invalid UTF-8 model entry", tool: repositoryScaffoldTool, args: strings.Replace(repositoryScaffoldArgs, "system_model", string([]byte{0xff}), 1)},
		{name: "unpaired high surrogate", tool: repositoryScaffoldTool, args: strings.Replace(repositoryScaffoldArgs, "system_model", `\uD800`, 1)},
		{name: "unpaired low surrogate", tool: repositoryScaffoldTool, args: strings.Replace(repositoryScaffoldArgs, "system_model", `\uDC00`, 1)},
		{name: "unsupported tool", tool: "syseng_unknown", args: repositoryScaffoldArgs},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dispatches := 0
			_, err := codexadapter.CallRepositoryScaffold(context.Background(), tc.tool, json.RawMessage(tc.args), &contracts.AgentAttempt{}, true,
				func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					dispatches++
					return contracts.ScaffoldReply{}, nil
				})
			if err == nil {
				t.Fatal("CallRepositoryScaffold() error = nil, want rejection")
			}
			if dispatches != 0 {
				t.Fatalf("dispatch count = %d, want 0", dispatches)
			}
		})
	}
}

func TestCallRepositoryScaffoldPreservesValidUnicode(t *testing.T) {
	for _, tc := range []struct{ encoded, decoded string }{
		{`\uD83D\uDE80`, "🚀"},
		{`\\uD800`, `\uD800`},
		{`\uFFFD`, "�"},
	} {
		args := strings.Replace(repositoryScaffoldArgs, "system_model", tc.encoded, 1)
		calls := 0
		_, err := codexadapter.CallRepositoryScaffold(context.Background(), repositoryScaffoldTool, json.RawMessage(args), &contracts.AgentAttempt{}, true,
			func(_ context.Context, dispatched contracts.AgentDispatch) (contracts.WorkflowReply, error) {
				calls++
				want := "model/" + tc.decoded + ".sysml"
				if got := dispatched.Request.(contracts.GenerateScaffold).Model.ModelEntry; got != want {
					t.Errorf("model entry = %q, want %q", got, want)
				}
				return contracts.ScaffoldReply{Scaffold: &artifactcontracts.RepositoryScaffold{}}, nil
			})
		if err != nil || calls != 1 {
			t.Fatalf("arguments %q: error = %v, dispatches = %d", tc.encoded, err, calls)
		}
	}
}

func TestCallRepositoryScaffoldRejectsPreCanceledContextBeforeDispatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dispatches := 0
	_, err := codexadapter.CallRepositoryScaffold(ctx, repositoryScaffoldTool, json.RawMessage(repositoryScaffoldArgs), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.ScaffoldReply{}, nil
		})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CallRepositoryScaffold() error = %v, want context.Canceled", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
}
