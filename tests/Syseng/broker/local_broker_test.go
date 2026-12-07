package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	syseng "github.com/rabii-chaarani/syseng/src/Syseng"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestDispatchEngineerWorkflowPreservesUC06CallAndReply(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	connections := syseng.NewConnections()
	callHandled := make(chan contracts.EngineerCall, 1)
	serviceDone := make(chan error, 1)
	clarification := "select the changed feature before investigating"
	wantReply := contracts.InvestigationReply{Clarification: &clarification}

	go func() {
		serviceDone <- broker.DispatchEngineerWorkflow(ctx, connections.SysengBrokerEngineerWorkflows,
			func(_ context.Context, call contracts.EngineerCall) contracts.WorkflowReply {
				callHandled <- call
				return wantReply
			})
	}()

	var output bytes.Buffer
	err := engineerCli.Run(ctx, []string{
		"investigate",
		"--snapshot-key", "model-rev-17",
		"--model-entry", "model/system_model.sysml",
		"--selection", "SysengCodeEvidence::investigateFeatureWorkflow",
		"--repository-snapshot-key", "repo-rev-8",
		"--symptom", "the workflow loses the selected tests",
	}, connections.SysengEngineerCliWorkflows, &output)
	if err != nil {
		t.Fatalf("engineer CLI call failed: %v", err)
	}

	select {
	case call := <-callHandled:
		request, ok := call.(contracts.InvestigateFeature)
		if !ok {
			t.Fatalf("handler received %T, want UC06 InvestigateFeature", call)
		}
		if request.Model != (contracts.ModelSelection{SnapshotKey: "model-rev-17", ModelEntry: "model/system_model.sysml"}) {
			t.Errorf("handler received model %+v", request.Model)
		}
		if request.Selection == nil || *request.Selection != "SysengCodeEvidence::investigateFeatureWorkflow" {
			t.Errorf("handler received selection %v", request.Selection)
		}
		if request.Repository == nil || request.Repository.SnapshotKey != "repo-rev-8" {
			t.Errorf("handler received repository %+v", request.Repository)
		}
		if len(request.Symptoms) != 1 || request.Symptoms[0] != "the workflow loses the selected tests" {
			t.Errorf("handler received symptoms %v", request.Symptoms)
		}
	case <-ctx.Done():
		t.Fatal("broker did not dispatch the engineer workflow call")
	}

	select {
	case err := <-serviceDone:
		if err != nil {
			t.Fatalf("broker dispatch failed: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("broker did not finish the engineer workflow dispatch")
	}

	wantJSON, err := json.Marshal(wantReply)
	if err != nil {
		t.Fatal(err)
	}
	if output.String() != string(wantJSON)+"\n" {
		t.Errorf("CLI output = %q, want %s", output.String(), wantJSON)
	}
}
