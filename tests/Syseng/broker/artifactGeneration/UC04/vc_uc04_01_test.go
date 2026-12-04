// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import (
	"context"
	"reflect"
	"testing"

	component "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestVCUC0401(t *testing.T) {
	ctx := context.Background()
	samples := []struct {
		name       string
		components []contracts.ModelledComponent
		want       [][]string
	}{
		{"original", []contracts.ModelledComponent{
			{ComponentName: "Engine"},
			{ComponentName: "Worker", OwningComponents: []string{"Engine"}},
		}, [][]string{{"Engine"}, {"Engine", "Worker"}}},
		{"moved", []contracts.ModelledComponent{
			{ComponentName: "Worker", OwningComponents: []string{"NewOwner"}},
		}, [][]string{{"NewOwner", "Worker"}}},
		{"empty", nil, [][]string{}},
	}
	for _, sample := range samples {
		t.Run(sample.name, func(t *testing.T) {
			submission := contracts.ScaffoldSubmission{Components: sample.components}
			result, trace, err := component.RunGenerateRepositoryScaffoldWorkflow(ctx,
				component.GenerateRepositoryScaffoldWorkflowInput{Submitted: submission}, nil)
			if err != nil || result.Scaffold == nil || result.Blocker != nil {
				t.Fatalf("scaffold reply %+v, error %v, trace %v", result, err, trace)
			}
			paths := make([][]string, 0, len(result.Scaffold.Directories))
			for _, directory := range result.Scaffold.Directories {
				paths = append(paths, []string(directory.Segments))
			}
			if !reflect.DeepEqual(paths, sample.want) {
				t.Fatalf("scaffold paths %v, want %v", paths, sample.want)
			}
			if sample.name == "original" && reflect.DeepEqual(paths, [][]string{{"Worker"}}) {
				t.Fatal("accepted the wrong-placement control")
			}
			value, err := modelvalue.FromGo(submission)
			if err != nil {
				t.Fatal(err)
			}
			instance, err := component.NewRepositoryScaffoldInvocation(modelvalue.Slots{"submission": value}, nil)
			if err != nil {
				t.Fatal(err)
			}
			state, err := instance.Start(ctx)
			if err != nil || state.State != "scaffoldReturned" {
				t.Fatalf("lifecycle %+v, error %v", state, err)
			}
		})
	}
}
