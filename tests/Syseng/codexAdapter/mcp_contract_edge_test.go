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
)

const (
	contractTestTool = "syseng_component_structure"
	contractTestArgs = `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"snapshot"},"selection":"McpAdapter","intendedUse":"setup"}`
)

func TestCallRejectsPreCanceledContextBeforeDispatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	dispatches := 0
	_, err := codexadapter.Call(ctx, contractTestTool, json.RawMessage(contractTestArgs), &contracts.AgentAttempt{},
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.ComponentStructureReply{Structure: &artifactcontracts.ComponentStructure{}}, nil
		})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Call() error = %v, want context.Canceled", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
}

func TestCallRequiresExactlyOneComponentStructureReplyBranch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply contracts.ComponentStructureReply
	}{
		{name: "neither branch"},
		{name: "both branches", reply: contracts.ComponentStructureReply{
			Structure: &artifactcontracts.ComponentStructure{},
			Failure:   &artifactcontracts.GenerationFailure{},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dispatches := 0
			_, err := codexadapter.Call(context.Background(), contractTestTool, json.RawMessage(contractTestArgs), &contracts.AgentAttempt{},
				func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					dispatches++
					return tc.reply, nil
				})
			if err == nil {
				t.Fatal("Call() error = nil, want invalid reply rejection")
			}
			if dispatches != 1 {
				t.Fatalf("dispatch count = %d, want 1", dispatches)
			}
		})
	}
}

func TestCallPreservesFailureOnlyComponentStructureReply(t *testing.T) {
	want := contracts.ComponentStructureReply{Failure: &artifactcontracts.GenerationFailure{Reason: "unreadable model"}}
	result, err := codexadapter.Call(context.Background(), contractTestTool, json.RawMessage(contractTestArgs), &contracts.AgentAttempt{},
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) { return want, nil })
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if !reflect.DeepEqual(result.StructuredContent, want) {
		t.Fatalf("structured content = %#v, want %#v", result.StructuredContent, want)
	}
	wantText, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Type != "text" || result.Content[0].Text != string(wantText) {
		t.Fatalf("content = %#v, want one text block containing %s", result.Content, wantText)
	}
}

func TestCallRejectsNoncanonicalArgumentFieldNames(t *testing.T) {
	for _, tc := range []struct {
		name string
		args string
	}{
		{name: "model", args: strings.Replace(contractTestArgs, `"model":`, `"Model":`, 1)},
		{name: "intendedUse", args: strings.Replace(contractTestArgs, `"intendedUse":`, `"intendeduse":`, 1)},
		{name: "nested modelEntry", args: strings.Replace(contractTestArgs, `"modelEntry":`, `"ModelEntry":`, 1)},
		{name: "nested snapshotKey", args: strings.Replace(contractTestArgs, `"snapshotKey":`, `"SnapshotKey":`, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dispatches := 0
			_, err := codexadapter.Call(context.Background(), contractTestTool, json.RawMessage(tc.args), &contracts.AgentAttempt{},
				func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					dispatches++
					return contracts.ComponentStructureReply{}, nil
				})
			if err == nil {
				t.Fatal("Call() error = nil, want noncanonical field rejection")
			}
			if dispatches != 0 {
				t.Fatalf("dispatch count = %d, want 0", dispatches)
			}
		})
	}
}
