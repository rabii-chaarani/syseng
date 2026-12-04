package codexAdapter_test

import (
	"context"
	"encoding/json"
	"testing"

	artifactcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCallRejectsDuplicateModelPropertiesBeforeDispatch(t *testing.T) {
	const args = `{"model":{"ModelEntry":"model/system_model.sysml"},"model":{"snapshotKey":"snapshot"},"selection":"McpAdapter","intendedUse":"setup"}`

	dispatches := 0
	_, err := codexadapter.Call(context.Background(), contractTestTool, json.RawMessage(args), &contracts.AgentAttempt{},
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.ComponentStructureReply{Failure: &artifactcontracts.GenerationFailure{Reason: "rejected"}}, nil
		})
	if dispatches != 0 {
		t.Fatalf("dispatch count = %d, want 0", dispatches)
	}
	if err == nil {
		t.Fatal("Call() error = nil, want duplicate model rejection")
	}
}
