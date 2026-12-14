package engineerCli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func planStartArgs(revision string, selections ...string) []string {
	args := []string{"plan", "start", "--model-revision", revision}
	for _, selection := range selections {
		args = append(args, "--scenario-selection", selection)
	}
	return args
}

func TestRunPlanStartIsDisabledByDefault(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "")
	requests := make(chan contracts.EngineerCall, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- contracts.PlanningReply{}
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

	err := engineercli.Run(context.Background(), planStartArgs("model-17", "Report"), peer, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "plan start command is disabled") {
		t.Fatalf("Run error = %v, want default-off plan start error", err)
	}
	if len(requests) != 0 {
		t.Fatalf("workflow dispatches = %d, want 0", len(requests))
	}
}

func TestRunPlanStartValidatesRequiredInputsBeforeDispatch(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "missing model revision", args: planStartArgs("", "Report"), wantErr: "plan start requires --model-revision and at least one --scenario-selection"},
		{name: "missing scenario selection", args: planStartArgs("model-17"), wantErr: "plan start requires --model-revision and at least one --scenario-selection"},
		{name: "missing both inputs", args: []string{"plan", "start"}, wantErr: "plan start requires --model-revision and at least one --scenario-selection"},
		{name: "single token plan start", args: []string{"plan start", "--model-revision", "model-17", "--scenario-selection", "Report"}, wantErr: "unsupported engineer command"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := make(chan contracts.EngineerCall, 1)
			replies := make(chan contracts.WorkflowReply, 1)
			replies <- contracts.PlanningReply{}
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

			err := engineercli.Run(context.Background(), tc.args, peer, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Run error = %v, want %q", err, tc.wantErr)
			}
			if len(requests) != 0 {
				t.Fatalf("workflow dispatches = %d, want 0", len(requests))
			}
		})
	}
}

func TestRunPlanStartDispatchesTypedRequestAndRendersReplies(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	outcome := "complete the workflow"
	cases := []struct {
		name  string
		reply contracts.WorkflowReply
	}{
		{
			name: "saved plan",
			reply: contracts.PlanningReply{
				RequestId: "request-8",
				Outcome:   "plan",
				Details:   modelvalue.List[string]{"saved"},
				ReturnedPlan: &brokercontracts.ImplementationPlan{Tasks: modelvalue.Nonempty[brokercontracts.ImplementationTask]{
					{SourceElement: "SysengModel::Feature", Prerequisites: modelvalue.List[string]{"UC02"}, ObservableOutcome: &outcome, Actions: modelvalue.List[string]{"implement"}, Components: modelvalue.List[string]{"engineer"}, Interfaces: modelvalue.List[string]{"StartPlanning"}, VerificationCases: modelvalue.List[string]{"VC-UC02-01"}, GapNotes: modelvalue.List[string]{"unlinked evidence"}},
				}},
			},
		},
		{name: "unresolved selection blocker", reply: &contracts.PlanningReply{RequestId: "request-9", Outcome: "unresolvedSelections", Details: modelvalue.List[string]{"Unknown"}}},
		{name: "modeled model gap blocker", reply: contracts.PlanningReply{RequestId: "request-10", Outcome: "blockingModelGap", Details: modelvalue.List[string]{"missing acceptance criterion"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			replies := make(chan contracts.WorkflowReply, 1)
			replies <- tc.reply
			requests := make(chan contracts.EngineerCall, 1)
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
			var output bytes.Buffer

			if err := engineercli.Run(context.Background(), planStartArgs("model-17", "Report", "Review"), peer, &output); err != nil {
				t.Fatalf("Run returned error: %v", err)
			}
			var dispatched contracts.EngineerCall
			select {
			case dispatched = <-requests:
			default:
				t.Fatal("Run returned without dispatching the planning request")
			}
			request, ok := dispatched.(contracts.StartPlanning)
			if !ok {
				t.Fatalf("dispatched request = %T, want contracts.StartPlanning", dispatched)
			}
			wantRequest := contracts.StartPlanning{ModelRevision: "model-17", ScenarioSelections: modelvalue.Nonempty[string]{"Report", "Review"}}
			if !reflect.DeepEqual(request, wantRequest) {
				t.Fatalf("dispatched request = %#v, want %#v", request, wantRequest)
			}
			wantJSON, err := json.Marshal(tc.reply)
			if err != nil {
				t.Fatalf("marshal expected reply: %v", err)
			}
			if output.String() != string(wantJSON)+"\n" {
				t.Fatalf("rendered reply = %q, want %s", output.String(), wantJSON)
			}
		})
	}
}

func TestRunPlanStartRejectsInvalidReplies(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	cases := []struct {
		name    string
		reply   contracts.WorkflowReply
		closed  bool
		wantErr string
	}{
		{name: "wrong type", reply: contracts.InvestigationReply{}, wantErr: "unexpected engineer workflow reply type"},
		{name: "nil typed reply", reply: (*contracts.PlanningReply)(nil), wantErr: "nil planning reply"},
		{name: "closed channel", closed: true, wantErr: "engineer workflow reply channel is closed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			replies := make(chan contracts.WorkflowReply, 1)
			if tc.closed {
				close(replies)
			} else {
				replies <- tc.reply
			}
			requests := make(chan contracts.EngineerCall, 1)
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

			err := engineercli.Run(context.Background(), planStartArgs("model-17", "Report"), peer, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Run error = %v, want %q", err, tc.wantErr)
			}
			if len(requests) != 1 {
				t.Fatalf("workflow dispatches = %d, want 1 before reply validation", len(requests))
			}
		})
	}
}
