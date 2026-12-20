package verification_test

import (
	"context"
	"testing"

	artifactgeneration "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC05SourceGenerationInvocationRequiresSourceEmission(t *testing.T) {
	ctx := context.Background()
	invocation, err := artifactgeneration.NewSourceGenerationInvocation(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	started, err := invocation.Start(ctx)
	if err != nil || started.State != "awaitingSubmission" {
		t.Fatalf("start state = %q, error = %v; want awaitingSubmission", started.State, err)
	}

	result, err := invocation.SendSourceInvocationInput(ctx, agcontracts.SourceInvocationInput{
		Request: agcontracts.SourceRequest{
			ModelReadable:  true,
			TargetLanguage: "Go",
			LanguageUsable: true,
			Parts: []agcontracts.PartEvidence{{
				PartName:                          "SysengModel::Logic::Gate",
				BehaviourAndDependenciesSpecified: true,
				FullFileKeys:                      []string{"Logic/Gate.go"},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.State != "executionFailed" {
		t.Fatalf("state = %q, want executionFailed", result.State)
	}
	fault, err := modelvalue.ToGo[*string](result.Slots["executionFault"], nil)
	if err != nil || fault == nil || *fault != "source emission is missing" {
		t.Fatalf("execution fault = %v, error = %v; want source emission is missing", fault, err)
	}
}
