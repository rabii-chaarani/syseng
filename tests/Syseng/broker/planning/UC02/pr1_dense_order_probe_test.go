package verification_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestPR1DensePrerequisiteOrderProbe(t *testing.T) {
	for _, sample := range []struct {
		nodes    int
		deadline time.Duration
	}{{4, 5 * time.Second}, {18, 100 * time.Millisecond}} {
		t.Run(fmt.Sprint(sample.nodes), func(t *testing.T) {
			const revision = "dense-order"
			const rule = "declared prerequisites"
			names := make([]string, sample.nodes)
			tasks := make([]broker.ImplementationTask, sample.nodes)
			var edges []broker.PrerequisiteLink
			outcome := "Completed"
			for i := range names {
				names[i] = fmt.Sprintf("Task%02d", i)
				tasks[i] = broker.ImplementationTask{
					SourceElement: names[i], ObservableOutcome: &outcome,
				}
				for _, prerequisite := range names[:i] {
					edges = append(edges, broker.PrerequisiteLink{
						Dependent: names[i], Prerequisite: prerequisite,
					})
				}
			}
			input := planning.GenerateImplementationPlanWorkflowInput{
				CallerId: "engineer",
				PlanningInput: pc.NewPlanningCall{
					ModelRevision: revision, ScenarioSelections: []string{names[len(names)-1]},
				},
				ObservationSet: pc.PlanningAttempt{
					AllocatedId:   "dense-probe",
					SaveSucceeded: true,
					Revisions: []pc.PlanningRevision{{
						RevisionKey: revision, ScenarioNames: names, DeclaredLinks: edges, TasksByIdentity: tasks,
					}},
					ConfiguredRules: []broker.ConfiguredPlanningRule{{Content: rule}},
					ResolvedRules:   []broker.ResolvedPlanningRule{{Content: rule}},
				},
			}
			providers := modelruntime.Providers{
				"SysengUC02Save::SaveAndReturn::saveCandidate": func(_ context.Context, supplied modelvalue.Slots) (modelvalue.Slots, error) {
					if receipt, ok := supplied["modeledReceipt"]; ok {
						return modelvalue.Slots{"stored": receipt}, nil
					}
					return modelvalue.Slots{"saved": true}, nil
				},
			}
			ctx, cancel := context.WithTimeout(context.Background(), sample.deadline)
			defer cancel()
			start := time.Now()
			output, _, err := planning.RunGenerateImplementationPlanWorkflow(ctx, input, providers)
			elapsed := time.Since(start)
			t.Logf("%d tasks, %d declared edges, deadline %s, elapsed %s, context %v, error %v", sample.nodes, len(edges), sample.deadline, elapsed, ctx.Err(), err)
			if err != nil {
				t.Fatal(err)
			}
			reply := output.Result
			if reply.Outcome != "plan" || reply.ReturnedPlan == nil || reply.Record == nil || !reply.Record.Closed {
				t.Fatalf("expected a complete plan and a closed request, received %+v", reply)
			}
			if len(reply.ReturnedPlan.Tasks) != len(names) {
				t.Fatalf("expected %d tasks, received %d", len(names), len(reply.ReturnedPlan.Tasks))
			}
			for i, task := range reply.ReturnedPlan.Tasks {
				if task.SourceElement != names[i] || !slices.Equal(task.Prerequisites, names[:i]) {
					t.Fatalf("task at position %d: got %s with %v, want %s with %v", i, task.SourceElement, task.Prerequisites, names[i], names[:i])
				}
			}
		})
	}
}
