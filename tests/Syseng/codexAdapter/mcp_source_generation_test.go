package codexAdapter_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	workflowcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const (
	sourceGenerationTool = "syseng_generate_source"
	sourceGenerationArgs = `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"d28e37ec2afc03e2bd9687bf43c72b9e2aa1548dd227cd3221685d714e98b969"},"targetLanguage":"Go"}`
)

func TestCallGenerateSourceRequiresOptIn(t *testing.T) {
	dispatches := 0
	_, err := codexadapter.CallGenerateSource(context.Background(), sourceGenerationTool, json.RawMessage(sourceGenerationArgs), &contracts.AgentAttempt{}, false,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.SourceGenerationReply{}, nil
		})
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("CallGenerateSource() error = %v, want disabled error", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
}

func TestCallGenerateSourceDispatchesTypedRequestAndPreservesReply(t *testing.T) {
	args := strings.Replace(sourceGenerationArgs, "system_model", `\uD83D\uDE80`, 1)
	fingerprint := "observer-fingerprint"
	observed := contracts.AgentAttempt{
		Caller:             contracts.AuthenticatedCaller{PrincipalId: "codex-agent", ProjectId: "syseng-project", Role: contracts.CallerRoleAgent},
		ProfileId:          "codex-profile",
		AttemptId:          "attempt-05",
		Operation:          sourceGenerationTool,
		ActualRoute:        "mcp",
		RequestFingerprint: &fingerprint,
	}
	wantRequest := contracts.GenerateSource{
		Model:          contracts.ModelSelection{ModelEntry: "model/🚀.sysml", SnapshotKey: "d28e37ec2afc03e2bd9687bf43c72b9e2aa1548dd227cd3221685d714e98b969"},
		TargetLanguage: "Go",
	}
	language := "Go"
	wantReply := contracts.SourceGenerationReply{
		Files:                   modelvalue.List[workflowcontracts.SourceFile]{{Path: "src/FeatureGate/feature.go", Contents: "package feature\n\nfunc Enabled() bool { return true }\n"}},
		ReplyLanguage:           &language,
		ReturnedFiles:           modelvalue.List[string]{"src/FeatureGate/feature.go"},
		RemainingImplementation: modelvalue.List[string]{"FeatureGateStub.Run"},
		AffectedParts:           modelvalue.List[string]{"FeatureGate", "FeatureGateStub"},
		UnresolvedDependencies:  modelvalue.List[string]{},
		Blockers:                modelvalue.List[string]{},
		Incomplete:              true,
	}
	dispatches := 0
	result, err := codexadapter.CallGenerateSource(context.Background(), sourceGenerationTool, json.RawMessage(args), &observed, true,
		func(_ context.Context, got contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			if want := (contracts.AgentDispatch{Attempt: observed, Request: wantRequest}); !reflect.DeepEqual(got, want) {
				t.Errorf("dispatch = %#v, want unchanged observation and typed request %#v", got, want)
			}
			return wantReply, nil
		})
	if err != nil {
		t.Fatalf("CallGenerateSource() error = %v", err)
	}
	if dispatches != 1 {
		t.Fatalf("dispatch count = %d, want 1", dispatches)
	}
	if !reflect.DeepEqual(result.StructuredContent, wantReply) {
		t.Fatalf("structured content = %#v, want typed partial reply %#v", result.StructuredContent, wantReply)
	}
	wantText, err := json.Marshal(wantReply)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Type != "text" || result.Content[0].Text != string(wantText) {
		t.Fatalf("content = %#v, want one text block containing %s", result.Content, wantText)
	}
}

func TestCallGenerateSourcePreservesZeroFileBlockerReply(t *testing.T) {
	want := contracts.SourceGenerationReply{
		Files:                   modelvalue.List[workflowcontracts.SourceFile]{},
		ReturnedFiles:           modelvalue.List[string]{},
		RemainingImplementation: modelvalue.List[string]{},
		AffectedParts:           modelvalue.List[string]{"FeatureGate"},
		UnresolvedDependencies:  modelvalue.List[string]{"FeatureGateProtocol"},
		Blockers:                modelvalue.List[string]{"empty generation scope"},
		Incomplete:              true,
	}
	result, err := codexadapter.CallGenerateSource(context.Background(), sourceGenerationTool, json.RawMessage(sourceGenerationArgs), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) { return want, nil })
	if err != nil {
		t.Fatalf("CallGenerateSource() error = %v", err)
	}
	if !reflect.DeepEqual(result.StructuredContent, want) {
		t.Fatalf("structured content = %#v, want zero-file blocker %#v", result.StructuredContent, want)
	}
	wantText, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Text != string(wantText) {
		t.Fatalf("content = %#v, want blocker text %s", result.Content, wantText)
	}
}

func TestCallGenerateSourcePreservesUnusableLanguageForOwner(t *testing.T) {
	for _, language := range []string{"", "  "} {
		encoded, err := json.Marshal(language)
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Replace(sourceGenerationArgs, `"Go"`, string(encoded), 1)
		want := contracts.SourceGenerationReply{
			Blockers:   modelvalue.List[string]{"target language cannot be used"},
			Incomplete: true,
		}
		dispatches := 0
		result, err := codexadapter.CallGenerateSource(context.Background(), sourceGenerationTool, json.RawMessage(args), &contracts.AgentAttempt{}, true,
			func(_ context.Context, call contracts.AgentDispatch) (contracts.WorkflowReply, error) {
				dispatches++
				if got := call.Request.(contracts.GenerateSource).TargetLanguage; got != language {
					t.Errorf("forwarded language = %q, want %q", got, language)
				}
				return want, nil
			})
		if err != nil || dispatches != 1 || !reflect.DeepEqual(result.StructuredContent, want) {
			t.Fatalf("language %q: error = %v, dispatches = %d, result = %#v", language, err, dispatches, result.StructuredContent)
		}
	}
}

func TestCallGenerateSourceRejectsInvalidInputsBeforeDispatch(t *testing.T) {
	for _, tc := range []struct {
		name string
		tool string
		args []byte
	}{
		{name: "malformed JSON", tool: sourceGenerationTool, args: []byte(`{"model":`)},
		{name: "duplicate top-level field", tool: sourceGenerationTool, args: []byte(strings.TrimSuffix(sourceGenerationArgs, "}") + `,"targetLanguage":"Rust"}`)},
		{name: "unsupported field", tool: sourceGenerationTool, args: []byte(strings.TrimSuffix(sourceGenerationArgs, "}") + `,"selection":"McpAdapter"}`)},
		{name: "noncanonical field", tool: sourceGenerationTool, args: []byte(strings.Replace(sourceGenerationArgs, `"targetLanguage"`, `"TargetLanguage"`, 1))},
		{name: "unsupported nested field", tool: sourceGenerationTool, args: []byte(`{"model":{"modelEntry":"model.sysml","snapshotKey":"snapshot","extra":"value"},"targetLanguage":"Go"}`)},
		{name: "missing model entry", tool: sourceGenerationTool, args: []byte(`{"model":{"snapshotKey":"snapshot"},"targetLanguage":"Go"}`)},
		{name: "missing target language", tool: sourceGenerationTool, args: []byte(`{"model":{"modelEntry":"model.sysml","snapshotKey":"snapshot"}}`)},
		{name: "null target language", tool: sourceGenerationTool, args: []byte(strings.Replace(sourceGenerationArgs, `"Go"`, `null`, 1))},
		{name: "numeric target language", tool: sourceGenerationTool, args: []byte(strings.Replace(sourceGenerationArgs, `"Go"`, `12`, 1))},
		{name: "invalid UTF-8", tool: sourceGenerationTool, args: []byte(strings.Replace(sourceGenerationArgs, "system_model", string([]byte{0xff}), 1))},
		{name: "unpaired high surrogate", tool: sourceGenerationTool, args: []byte(strings.Replace(sourceGenerationArgs, "system_model", `\uD800`, 1))},
		{name: "unpaired low surrogate", tool: sourceGenerationTool, args: []byte(strings.Replace(sourceGenerationArgs, "system_model", `\uDC00`, 1))},
		{name: "unsupported tool", tool: "syseng_unknown", args: []byte(sourceGenerationArgs)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dispatches := 0
			_, err := codexadapter.CallGenerateSource(context.Background(), tc.tool, json.RawMessage(tc.args), &contracts.AgentAttempt{}, true,
				func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					dispatches++
					return contracts.SourceGenerationReply{}, nil
				})
			if err == nil {
				t.Fatal("CallGenerateSource() error = nil, want rejection")
			}
			if dispatches != 0 {
				t.Fatalf("dispatch count = %d, want 0", dispatches)
			}
		})
	}
}

func TestCallGenerateSourceRejectsPreCanceledContextBeforeDispatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dispatches := 0
	_, err := codexadapter.CallGenerateSource(ctx, sourceGenerationTool, json.RawMessage(sourceGenerationArgs), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.SourceGenerationReply{}, nil
		})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CallGenerateSource() error = %v, want context.Canceled", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
}

func TestCallGenerateSourceRejectsWrongReplyType(t *testing.T) {
	_, err := codexadapter.CallGenerateSource(context.Background(), sourceGenerationTool, json.RawMessage(sourceGenerationArgs), &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			return contracts.ScaffoldReply{}, nil
		})
	if err == nil || !strings.Contains(err.Error(), "SourceGenerationReply") {
		t.Fatalf("CallGenerateSource() error = %v, want SourceGenerationReply type error", err)
	}
}
