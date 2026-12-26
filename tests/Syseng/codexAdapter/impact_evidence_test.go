package codexAdapter_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestImpactEvidenceMCP(t *testing.T) {
	const name = "syseng_assess_impact_with_evidence"
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
	calls := make(chan api.AgentDispatch, 2)
	reply := make(chan api.WorkflowReply, 2)
	reply <- api.ChangeImpactEvidenceReply{Kind: api.ImpactChangeKindCompleted, Incomplete: true, UnresolvedChangeEvidence: []string{"completed change comparison unavailable"}}
	reply <- api.ChangeImpactReply{}
	cs := catalogSession(t, true, "codex-cli", func(_ context.Context, id any, op string) (api.AgentAttempt, api.AgentDispatchPortPeer, error) {
		a := api.AgentAttempt{Caller: api.AuthenticatedCaller{Role: api.CallerRoleAgent, ProjectId: "p", PrincipalId: "a"}, ProfileId: "codex-cli", AttemptId: fmt.Sprint(id), Operation: op, ActualRoute: "mcp"}
		replies := make(chan api.WorkflowReply, 1)
		replies <- <-reply
		return a, api.AgentDispatchPortPeer{Dispatch: calls, Reply: replies}, nil
	})
	catalog, err := cs.ListTools(t.Context(), nil)
	if err != nil || len(catalog.Tools) != len(catalogCases())+1 {
		t.Fatal("wrong opt-in catalog", err)
	}
	params := &mcp.CallToolParams{Name: name, Arguments: json.RawMessage(`{"repository":{"snapshotKey":"head"},"targets":[],"kind":"completed"}`)}
	res, err := cs.CallTool(t.Context(), params)
	if err != nil || res.IsError || len(calls) != 1 {
		t.Fatalf("missing typed dispatch %v %v", res, err)
	}
	d := <-calls
	if _, ok := d.Request.(api.AssessChangeImpactWithEvidenceCall); !ok || d.Attempt.Operation != name {
		t.Fatalf("incorrect dispatch %+v", d)
	}

	if res, err = cs.CallTool(t.Context(), params); err != nil || !res.IsError || res.StructuredContent != nil {
		t.Fatal("legacy reply accepted", res, err)
	}
}
