// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import (
	"context"
	"testing"

	component "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestVCUC0402(t *testing.T) {
	ctx := context.Background()
	unreadable, badLayout := "model cannot be read", "owner of Worker is unresolved"
	for _, sample := range []struct {
		name       string
		submission contracts.ScaffoldSubmission
		want       string
	}{
		{"unreadable", contracts.ScaffoldSubmission{ReadDiagnostic: &unreadable}, unreadable},
		{"layout", contracts.ScaffoldSubmission{LayoutDiagnostic: &badLayout}, badLayout},
		{"both", contracts.ScaffoldSubmission{ReadDiagnostic: &unreadable, LayoutDiagnostic: &badLayout}, unreadable},
	} {
		t.Run(sample.name, func(t *testing.T) {
			reply, _, err := component.RunGenerateRepositoryScaffoldWorkflow(ctx,
				component.GenerateRepositoryScaffoldWorkflowInput{Submitted: sample.submission}, nil)
			if err != nil || reply.Blocker == nil || *reply.Blocker != sample.want || reply.Scaffold != nil {
				t.Fatalf("blocked reply %+v, error %v", reply, err)
			}
			value, err := modelvalue.FromGo(sample.submission)
			if err != nil {
				t.Fatal(err)
			}
			blocked, err := component.NewRepositoryScaffoldInvocation(modelvalue.Slots{"submission": value}, nil)
			if err != nil {
				t.Fatal(err)
			}
			state, err := blocked.Start(ctx)
			if err != nil || state.State != "generationBlocked" {
				t.Fatalf("blocked lifecycle %+v, error %v", state, err)
			}
			correction, err := modelvalue.FromGo(contracts.ScaffoldSubmission{
				Components: []contracts.ModelledComponent{{ComponentName: "Worker"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			corrected, err := component.NewRepositoryScaffoldInvocation(modelvalue.Slots{"submission": correction}, nil)
			if err != nil {
				t.Fatal(err)
			}
			state, err = corrected.Start(ctx)
			if err != nil || state.State != "scaffoldReturned" || blocked.Snapshot().State != "generationBlocked" {
				t.Fatalf("corrected lifecycle %+v, error %v, prior invocation %+v", state, err, blocked.Snapshot())
			}
		})
	}
}
