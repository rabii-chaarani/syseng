package codexAdapter_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	artifactcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestCallDispatchesComponentStructureAndRendersReply(t *testing.T) {
	const tool = "syseng_component_structure"
	const args = `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"d28e37ec2afc03e2bd9687bf43c72b9e2aa1548dd227cd3221685d714e98b969"},"selection":"McpAdapter","intendedUse":"setup"}`

	selection := "McpAdapter"
	wantRequest := contracts.GenerateComponentStructure{
		Model:       contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "d28e37ec2afc03e2bd9687bf43c72b9e2aa1548dd227cd3221685d714e98b969"},
		Selection:   &selection,
		IntendedUse: artifactcontracts.StructureUseSetup,
	}
	fingerprint := "observer-fingerprint"
	observed := contracts.AgentAttempt{
		Caller: contracts.AuthenticatedCaller{
			PrincipalId: "codex-agent",
			ProjectId:   "syseng-project",
			Role:        contracts.CallerRoleAgent,
		},
		ProfileId:          "codex-profile",
		AttemptId:          "attempt-17",
		Operation:          tool,
		ActualRoute:        "mcp",
		RequestFingerprint: &fingerprint,
	}
	wantReply := contracts.ComponentStructureReply{Structure: &artifactcontracts.ComponentStructure{
		IntendedUse:   artifactcontracts.StructureUseSetup,
		Folders:       modelvalue.List[string]{"src"},
		Modules:       modelvalue.List[string]{"Syseng"},
		InternalParts: modelvalue.List[string]{"McpAdapter"},
		Interfaces:    modelvalue.List[string]{"AgentDispatchPort"},
		Dependencies:  modelvalue.List[string]{},
	}}

	dispatches := 0
	result, err := codexadapter.Call(context.Background(), tool, json.RawMessage(args), &observed,
		func(_ context.Context, got contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			if want := (contracts.AgentDispatch{Attempt: observed, Request: wantRequest}); !reflect.DeepEqual(got, want) {
				t.Errorf("dispatch = %#v, want %#v", got, want)
			}
			return wantReply, nil
		})
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if dispatches != 1 {
		t.Fatalf("dispatch count = %d, want 1", dispatches)
	}
	if !reflect.DeepEqual(result.StructuredContent, wantReply) {
		t.Errorf("structured content = %#v, want %#v", result.StructuredContent, wantReply)
	}
	wantText, err := json.Marshal(wantReply)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Content) != 1 || result.Content[0].Type != "text" || result.Content[0].Text != string(wantText) {
		t.Errorf("content = %#v, want one text block containing %s", result.Content, wantText)
	}

	for _, tc := range []struct {
		name    string
		tool    string
		args    json.RawMessage
		attempt *contracts.AgentAttempt
	}{
		{name: "malformed input", tool: tool, args: json.RawMessage(`{`), attempt: &observed},
		{name: "unsupported tool", tool: "syseng_unknown", args: json.RawMessage(args), attempt: &observed},
		{name: "missing observation", tool: tool, args: json.RawMessage(`{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"d28e37ec2afc03e2bd9687bf43c72b9e2aa1548dd227cd3221685d714e98b969"},"intendedUse":"setup","attempt":{"attemptId":"caller-forged"}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			_, err := codexadapter.Call(context.Background(), tc.tool, tc.args, tc.attempt,
				func(_ context.Context, _ contracts.AgentDispatch) (contracts.WorkflowReply, error) {
					calls++
					return wantReply, nil
				})
			if err == nil {
				t.Fatal("Call() error = nil, want rejection")
			}
			if calls != 0 {
				t.Fatalf("dispatch count = %d, want 0", calls)
			}
		})
	}
}
