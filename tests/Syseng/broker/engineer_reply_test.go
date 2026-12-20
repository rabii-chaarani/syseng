package broker_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEngineerReplyBinding(t *testing.T) {
	for _, tc := range []struct {
		call  api.EngineerCall
		reply api.WorkflowReply
	}{
		{api.InvestigateFeature{}, api.InvestigationReply{}},
		{api.ReviewDesign{}, api.DesignReviewReply{}},
		{api.ExerciseScenario{}, api.ScenarioExerciseReply{}},
		{api.TraceCorrespondences{}, api.CorrespondenceReply{Counterparts: []string{"b", "a", "b"}}},
		{api.VerifyLinkedBehaviour{}, api.LinkedVerificationReply{}},
		{api.RequestEarlySimulation{ScenarioId: "s"}, api.EarlySimulationReply{Target: bc.UC01EarlyTarget{ScenarioId: "s", AttemptId: "inv"}}},
		{api.StartPlanning{}, api.PlanningReply{RequestId: "new"}},
		{&api.ContinuePlanning{RequestId: "original"}, &api.PlanningReply{RequestId: "original"}},
		{bc.ConfigurePlanningRules{}, api.PlanningRuleReply{}},
	} {
		t.Run(tc.call.ModelType(), func(t *testing.T) {
			checkEngineerReply(t, tc.call, tc.reply, true)
			checkEngineerReply(t, tc.call, api.ScaffoldReply{}, false)
		})
	}
	checkEngineerReply(t, api.ContinuePlanning{RequestId: "one"}, api.PlanningReply{RequestId: "two"}, false)
	checkEngineerReply(t, api.RequestEarlySimulation{ScenarioId: "one"}, api.EarlySimulationReply{Target: bc.UC01EarlyTarget{ScenarioId: "two", AttemptId: "inv"}}, false)
}

func checkEngineerReply(t *testing.T, call api.EngineerCall, reply api.WorkflowReply, want bool) {
	t.Helper()
	requests := make(chan api.EngineerCall, 1)
	replies := make(chan api.WorkflowReply, 1)
	requests <- call
	err := broker.DispatchEngineerWorkflow(t.Context(), api.EngineerWorkflowPort{Request: requests, Reply: replies}, func(context.Context, api.EngineerCall) api.WorkflowReply { return reply })
	if !want {
		if err == nil || len(replies) != 0 {
			t.Errorf("%T published mismatched %T (error %v)", call, reply, err)
		}
		return
	}
	if err != nil || len(replies) != 1 || !reflect.DeepEqual(<-replies, reply) {
		t.Errorf("%T lost matching %T: %v", call, reply, err)
	}
}

func TestEngineerReplyBindingCapturesOriginalRequest(t *testing.T) {
	requests := make(chan api.EngineerCall, 1)
	replies := make(chan api.WorkflowReply, 1)
	requests <- &api.ContinuePlanning{RequestId: "accepted"}
	err := broker.DispatchEngineerWorkflow(t.Context(), api.EngineerWorkflowPort{Request: requests, Reply: replies}, func(_ context.Context, call api.EngineerCall) api.WorkflowReply {
		call.(*api.ContinuePlanning).RequestId = "other"
		return api.PlanningReply{RequestId: "other"}
	})
	if err == nil || len(replies) != 0 {
		t.Fatal("handler replaced the admitted request identity")
	}
}
