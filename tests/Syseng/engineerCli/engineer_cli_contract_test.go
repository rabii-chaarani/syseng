package engineerCli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestRunDispatchesMissingSelectionForClarification(t *testing.T) {
	clarification := "select a feature"
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- &contracts.InvestigationReply{Clarification: &clarification}
	requests := make(chan contracts.EngineerCall, 1)
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
	var output bytes.Buffer
	args := []string{"investigate", "--snapshot-key", "model-42", "--model-entry", "SysengModel"}

	if err := engineercli.Run(context.Background(), args, peer, &output); err != nil {
		t.Fatalf("Run rejected an absent optional selection: %v", err)
	}
	dispatched := <-requests
	request, ok := dispatched.(contracts.InvestigateFeature)
	if !ok {
		t.Fatalf("dispatched request = %T, want contracts.InvestigateFeature", dispatched)
	}
	if request.Model != (contracts.ModelSelection{SnapshotKey: "model-42", ModelEntry: "SysengModel"}) {
		t.Fatalf("request model = %#v", request.Model)
	}
	if request.Selection != nil || request.Repository != nil || len(request.Symptoms) != 0 {
		t.Fatalf("request optional inputs = %#v, want absent", request)
	}
	var rendered contracts.InvestigationReply
	if err := json.Unmarshal(output.Bytes(), &rendered); err != nil {
		t.Fatalf("decode rendered typed clarification: %v", err)
	}
	if rendered.Clarification == nil || *rendered.Clarification != clarification {
		t.Fatalf("rendered clarification = %#v, want %q", rendered.Clarification, clarification)
	}
}

func TestRunForwardsSelectionSymptomsAndRepositorySnapshot(t *testing.T) {
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- contracts.InvestigationReply{}
	requests := make(chan contracts.EngineerCall, 1)
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
	args := []string{
		"investigate", "--snapshot-key", "model-42", "--model-entry", "SysengModel",
		"--selection", "checkout", "--symptom", "stuck", "--symptom", "slow", "--symptom", "stuck",
		"--repository-snapshot-key", "repo-9",
	}

	if err := engineercli.Run(context.Background(), args, peer, &bytes.Buffer{}); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	dispatched := <-requests
	request, ok := dispatched.(contracts.InvestigateFeature)
	if !ok {
		t.Fatalf("dispatched request = %T, want contracts.InvestigateFeature", dispatched)
	}
	if request.Selection == nil || *request.Selection != "checkout" {
		t.Fatalf("request selection = %#v, want checkout", request.Selection)
	}
	if got, want := request.Symptoms, []string{"stuck", "slow", "stuck"}; len(got) != len(want) {
		t.Fatalf("request symptoms = %#v, want %#v", got, want)
	} else {
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("request symptoms = %#v, want %#v", got, want)
			}
		}
	}
	if request.Repository == nil || request.Repository.SnapshotKey != "repo-9" {
		t.Fatalf("request repository = %#v, want snapshot repo-9", request.Repository)
	}
}

func TestRunDoesNotDispatchUnsupportedCommandOrMissingModelInputs(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "unsupported command", args: []string{"review-design"}},
		{name: "missing snapshot key", args: []string{"investigate", "--model-entry", "SysengModel"}},
		{name: "missing model entry", args: []string{"investigate", "--snapshot-key", "model-42"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := make(chan contracts.EngineerCall, 1)
			peer := contracts.EngineerWorkflowPortPeer{
				Request: requests,
				Reply:   make(chan contracts.WorkflowReply, 1),
			}
			if err := engineercli.Run(context.Background(), tc.args, peer, &bytes.Buffer{}); err == nil {
				t.Fatal("Run returned nil error")
			}
			if len(requests) != 0 {
				t.Fatalf("workflow dispatches = %d, want 0", len(requests))
			}
		})
	}
}
