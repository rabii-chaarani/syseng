package fixture_test

import (
	"context"
	"github.com/rabii-chaarani/syseng/src/Assembly/contracts"
	"github.com/rabii-chaarani/syseng/src/Assembly/relocated"
	"testing"
)

func TestModel(t *testing.T) {
	ctx := context.Background()
	output, _, err := relocated.RunCompute(ctx, relocated.ComputeInput{Operand: 41}, nil)
	if err != nil || output.Answer != 42 {
		t.Fatalf("workflow: %+v, %v", output, err)
	}
	job, err := relocated.NewJob(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	start, err := job.Start(ctx)
	if err != nil || start.State != "idle" {
		t.Fatalf("initial: %+v, %v", start, err)
	}
	end, err := job.SendRequest(ctx, contracts.Request{})
	if err != nil || end.State != "active" {
		t.Fatalf("transition: %+v, %v", end, err)
	}
}
