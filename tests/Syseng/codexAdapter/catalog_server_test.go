package codexAdapter_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	artifact "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type catalogCase struct {
	name    string
	args    string
	request contracts.AgentCall
	reply   contracts.WorkflowReply
}

func catalogCases() []catalogCase {
	return []catalogCase{
		{"syseng_design", `{"problemInput":{"text":"need help","supportingMaterialReferences":[]}}`, contracts.DesignCall{}, contracts.DesignReply{Reason: "clarification"}},
		{"syseng_plan_start", `{"modelRevision":"m","scenarioSelections":["s","s"]}`, contracts.StartPlanning{}, contracts.PlanningReply{RequestId: "one", Outcome: "blocked", Details: []string{"gap", "gap"}}},
		{"syseng_plan_continue", `{"requestId":"one","corrections":[{"unresolvedSelection":"s","replacementSelection":"s2"}]}`, contracts.ContinuePlanning{}, contracts.PlanningReply{RequestId: "one", Details: []string{}}},
		{"syseng_component_structure", `{"model":{"modelEntry":"m","snapshotKey":"r"},"intendedUse":"setup"}`, contracts.GenerateComponentStructure{}, contracts.ComponentStructureReply{Failure: &artifact.GenerationFailure{Reason: "missing"}}},
		{"syseng_repository_scaffold", `{"model":{"modelEntry":"m","snapshotKey":"r"}}`, contracts.GenerateScaffold{}, contracts.ScaffoldReply{Blocker: new("no project")}},
		{"syseng_generate_source", `{"model":{"modelEntry":"m","snapshotKey":"r"},"targetLanguage":"Go"}`, contracts.GenerateSource{}, nativeBlocker()},
		{"syseng_select_tests", `{"repository":{"snapshotKey":"r"},"changedPaths":["a","a"]}`, contracts.SelectTests{}, contracts.TestSelectionReply{UpdatesIncomplete: true, EstablishedEmptyRuns: []string{"x", "x"}}},
		{"syseng_assess_impact", `{"repository":{"snapshotKey":"r"},"targets":[]}`, contracts.AssessChangeImpact{}, contracts.ChangeImpactReply{Direct: []string{"z", "x", "z"}, Incomplete: true}},
		{"syseng_locate_edit_targets", `{"repository":{"snapshotKey":"r"},"intent":{"requiredRoles":[],"openQuestions":[]}}`, contracts.LocateEditTargets{}, contracts.EditLocationReply{Gaps: []string{"open"}}},
		{"syseng_examine_codebase", `{"repository":{"snapshotKey":"r"}}`, contracts.ExamineCodebase{}, contracts.ExaminationReply{}},
		{"syseng_validate_drafts", `{"examinationId":"e","drafts":["one"]}`, contracts.ValidateDrafts{}, contracts.DraftValidationReply{}},
	}
}

func catalogSession(t *testing.T, enabled bool, profile string, bind func(context.Context, any, string) (contracts.AgentAttempt, contracts.AgentDispatchPortPeer, error)) *mcp.ClientSession {
	t.Helper()
	server, err := adapter.NewCatalogServer(enabled, profile, bind)
	if err != nil {
		t.Fatal(err)
	}
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	ss, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: profile, Version: "1"}, nil)
	cs, err := client.Connect(ctx, clientTransport, &mcp.ClientSessionOptions{ProtocolVersion: nativeMCPProtocol})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func TestCatalogProfiles(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "0")
	for _, profile := range []string{"codex-desktop", "codex-cli", "claude-code"} {
		t.Run(profile, func(t *testing.T) {
			cases := catalogCases()
			observed := make(chan contracts.AgentDispatch, 1)
			cs := catalogSession(t, true, profile, func(ctx context.Context, id any, operation string) (contracts.AgentAttempt, contracts.AgentDispatchPortPeer, error) {
				a := contracts.AgentAttempt{Caller: contracts.AuthenticatedCaller{Role: contracts.CallerRoleAgent, ProjectId: "p", PrincipalId: "user"}, ProfileId: profile, AttemptId: fmt.Sprint(id), Operation: operation, RequestFingerprint: new("bound"), ActualRoute: "mcp"}
				replies := make(chan contracts.WorkflowReply, 1)
				for _, tc := range cases {
					if tc.name == operation {
						replies <- tc.reply
					}
				}
				close(replies)
				return a, contracts.AgentDispatchPortPeer{Dispatch: observed, Reply: replies}, nil
			})
			list, err := cs.ListTools(t.Context(), nil)
			if err != nil || len(list.Tools) != len(cases) {
				t.Fatalf("catalog %v, %v", list, err)
			}
			seen := map[string]bool{}
			for _, tc := range cases {
				res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: tc.name, Arguments: json.RawMessage(tc.args)})
				if err != nil || res.IsError || len(res.Content) != 1 {
					t.Fatalf("%s: %v, %v", tc.name, res, err)
				}
				var got contracts.AgentDispatch
				select {
				case got = <-observed:
				default:
					t.Fatal("missing dispatch")
				}
				if got.Attempt.ProfileId != profile || got.Attempt.Operation != tc.name || got.Attempt.AttemptId == "<nil>" || seen[got.Attempt.AttemptId] || got.Attempt.RequestFingerprint == nil || *got.Attempt.RequestFingerprint != "bound" || reflect.TypeOf(got.Request) != reflect.TypeOf(tc.request) {
					t.Fatalf("dispatch %+v", got)
				}
				seen[got.Attempt.AttemptId] = true
				expected := reflect.New(reflect.TypeOf(tc.request))
				if err := json.Unmarshal([]byte(tc.args), expected.Interface()); err != nil || !reflect.DeepEqual(expected.Elem().Interface(), got.Request) {
					t.Fatalf("request %s was changed: %+v, %v", tc.name, got.Request, err)
				}
				want, err := json.Marshal(tc.reply)
				if err != nil {
					t.Fatal(err)
				}
				var object any
				if json.Unmarshal(want, &object) != nil || !reflect.DeepEqual(object, res.StructuredContent) || res.Content[0].(*mcp.TextContent).Text != string(want) {
					t.Fatalf("%s reply %+v, want %s", tc.name, res, want)
				}
			}
		})
	}
}

func TestCatalogRejectsBeforeDispatch(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "0")
	cs := catalogSession(t, true, "claude-code", func(context.Context, any, string) (contracts.AgentAttempt, contracts.AgentDispatchPortPeer, error) {
		t.Error("invalid request reached trusted binder")
		return contracts.AgentAttempt{}, contracts.AgentDispatchPortPeer{}, fmt.Errorf("invalid")
	})
	for _, name := range []string{"unknown", "syseng_assess_impact_with_evidence"} {
		if _, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: map[string]any{}}); err == nil {
			t.Fatalf("expected protocol error for %s", name)
		}
	}
	for _, raw := range []string{`{}`, `{"repository":{"snapshotKey":"r"},"changedPaths":["\uD800"]}`, `{"repository":{"snapshotKey":"r"},"changedPaths":[],"changedPaths":["x"]}`, `{"repository":{"snapshotKey":"r"},"changedPaths":[null]}`, `{"repository":{"snapshotKey":"r"},"changedPaths":null}`, `{"repository":{"snapshotKey":"r","caller":"x"},"changedPaths":[]}`, `{"repository":{"snapshotKey":"r"},"changedPaths":[],"attemptId":"claimed"}`} {
		res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "syseng_select_tests", Arguments: json.RawMessage(raw)})
		if err != nil || !res.IsError {
			t.Fatalf("tool error for %s: %v, %v", raw, res, err)
		}
	}
	disabled := catalogSession(t, false, "codex-cli", nil)
	if _, err := disabled.CallTool(t.Context(), &mcp.CallToolParams{Name: "syseng_plan_start", Arguments: map[string]any{}}); err == nil {
		t.Fatal("disabled server exposed tools")
	}
}

func TestCatalogBindingAndReplyIsolation(t *testing.T) {
	for _, test := range []string{"wrong profile", "wrong role", "wrong operation", "wrong reply", "closed reply", "closed dispatch"} {
		t.Run(test, func(t *testing.T) {
			dispatch := make(chan contracts.AgentDispatch, 1)
			reply := make(chan contracts.WorkflowReply, 1)
			expect := 0
			if test == "wrong reply" || test == "closed reply" {
				expect = 1
			}
			cs := catalogSession(t, true, "codex-cli", func(ctx context.Context, id any, op string) (contracts.AgentAttempt, contracts.AgentDispatchPortPeer, error) {
				attempt := contracts.AgentAttempt{Caller: contracts.AuthenticatedCaller{Role: contracts.CallerRoleAgent, ProjectId: "p", PrincipalId: "a"}, ProfileId: "codex-cli", AttemptId: "id", Operation: op, ActualRoute: "mcp", RequestFingerprint: new("f")}
				switch test {
				case "wrong profile":
					attempt.ProfileId = "claude-code"
				case "wrong role":
					attempt.Caller.Role = contracts.CallerRoleEngineer
				case "wrong operation":
					attempt.Operation = "syseng_design"
				case "wrong reply":
					reply <- contracts.DesignReply{}
				case "closed dispatch":
					close(dispatch)
				}
				close(reply)
				return attempt, contracts.AgentDispatchPortPeer{Dispatch: dispatch, Reply: reply}, nil
			})
			result, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "syseng_plan_start", Arguments: json.RawMessage(catalogCases()[1].args)})
			if err != nil || !result.IsError || len(dispatch) != expect {
				t.Fatalf("unexpected result %v, %v, dispatch count %d", result, err, len(dispatch))
			}
		})
	}
}
