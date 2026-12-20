package verification_test

import (
	"context"
	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
)

type dispatchSession struct {
	scopedScenarioEvidence
	caller     api.AuthenticatedCaller
	invocation string
}

func (s dispatchSession) MatchesInvocation(caller api.AuthenticatedCaller, id string) bool {
	return s.caller == caller && s.invocation == id
}

func TestReviewInvocationBinding(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "engineer", ProjectId: "project", Role: api.CallerRoleEngineer}
	for _, tc := range []struct {
		name   string
		mutate func(*ports.WorkflowDispatch)
	}{
		{"matching", nil},
		{"other invocation", func(d *ports.WorkflowDispatch) { d.InvocationId = "other" }},
		{"other project", func(d *ports.WorkflowDispatch) { d.Caller.ProjectId = "other" }},
		{"other engineer", func(d *ports.WorkflowDispatch) { d.Caller.PrincipalId = "other" }},
		{"agent attempt", func(d *ports.WorkflowDispatch) { d.Attempt = &api.AgentAttempt{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := ports.WorkflowDispatch{Caller: caller, InvocationId: "inv", Request: api.ExerciseScenario{ModelKey: "model", ScenarioKey: "scenario"}}
			if tc.mutate != nil {
				tc.mutate(&d)
			}
			calls := 0
			session := dispatchSession{caller: caller, invocation: "inv"}
			session.prepare = func(context.Context, ports.ScenarioRequest) (ports.ScenarioPreparation, error) {
				calls++
				reason := "offline"
				return ports.ScenarioPreparation{Outcome: ports.ScenarioPreparationOutcomeUnreadableModel, Reason: &reason}, nil
			}
			in := make(chan ports.WorkflowDispatch, 1)
			out := make(chan *ports.StagedWorkflowResult, 1)
			in <- d
			err := owner.RunScenarioDispatch(t.Context(), ports.WorkflowDispatchPort{Dispatch: in, Staged: out}, session)
			if tc.mutate != nil {
				if err == nil || calls != 0 || len(out) != 0 {
					t.Fatalf("mismatched dispatch reached provider %d times and staged %d replies: %v", calls, len(out), err)
				}
			} else if err != nil || calls != 1 || len(out) != 1 {
				t.Fatalf("matching dispatch calls=%d staged=%d: %v", calls, len(out), err)
			}
		})
	}
}
