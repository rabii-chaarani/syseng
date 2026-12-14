// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import (
	"context"
	"reflect"
	"slices"
	"testing"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	component "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const uc02SaveSite = "SysengUC02Save::SaveAndReturn::saveCandidate"

type uc02Commit func(context.Context, broker.RequestEvidence, broker.ImplementationPlan) (broker.StoreReceipt, error)

func uc02Open(t *testing.T, commit uc02Commit) *component.PlanningRequest {
	t.Helper()
	providers := modelruntime.Providers{
		uc02SaveSite: func(ctx context.Context, slots modelvalue.Slots) (modelvalue.Slots, error) {
			active, err := modelvalue.ToGo[broker.RequestEvidence](slots["activeRecord"], nil)
			if err != nil {
				return nil, err
			}
			plan, err := modelvalue.ToGo[broker.ImplementationPlan](slots["toSave"], nil)
			if err != nil {
				return nil, err
			}
			receipt, err := commit(ctx, active, plan)
			if err != nil {
				return nil, err
			}
			return modelvalue.Slots{"saved": receipt.Committed}, nil
		},
	}
	instance, err := component.NewPlanningRequest(nil, providers, modelruntime.ObservationSites{uc02SaveSite: {"saved"}})
	if err != nil {
		t.Fatal(err)
	}
	state, err := instance.Start(context.Background())
	if err != nil || state.State != "awaitingSubmission" {
		t.Fatalf("initial state %q, error %v", state.State, err)
	}
	return instance
}

func uc02SaveRequest() contracts.StartPlanning {
	exported, published, reviewed := "export available", "report published", "review approves report"
	return contracts.StartPlanning{
		CallerId: "agent", ModelRevision: "old", ScenarioSelections: []string{"Report", "Review"},
		Observations: contracts.PlanningAttempt{
			AllocatedId: "R7", Pending: contracts.CallRouteFresh, SaveSucceeded: true,
			Revisions: []contracts.PlanningRevision{{
				RevisionKey: "old", ScenarioNames: []string{"Report", "Review", "Export"},
				TasksByIdentity: []broker.ImplementationTask{
					{SourceElement: "Export", ObservableOutcome: &exported},
					{SourceElement: "Report", ObservableOutcome: &published},
					{SourceElement: "Review", ObservableOutcome: &reviewed},
				},
			}},
			ConfiguredRules: []broker.ConfiguredPlanningRule{{Content: "explicit prerequisites"}},
			ResolvedRules:   []broker.ResolvedPlanningRule{{Content: "explicit prerequisites"}},
		},
	}
}

func uc02Reply(t *testing.T, result modelruntime.Snapshot, runErr error, state, outcome, recipient string) contracts.PlanningCallResult {
	t.Helper()
	if runErr != nil || result.State != state || !result.Accepted {
		t.Fatalf("state %q, accepted %t, error %v, want %q", result.State, result.Accepted, runErr, state)
	}
	reply, err := modelvalue.ToGo[contracts.PlanningCallResult](result.Slots["latestReply"], nil)
	if err != nil || reply.Outcome != outcome || reply.Recipient != recipient || reply.RequestId != "R7" {
		t.Fatalf("reply %+v, error %v, want %s to %s for R7", reply, err, outcome, recipient)
	}
	return reply
}

func uc02CheckPublication(t *testing.T, snapshot modelruntime.Snapshot, reply contracts.PlanningCallResult, committed broker.ImplementationPlan) {
	t.Helper()
	if reply.Record == nil || !reply.Record.Closed || !reflect.DeepEqual(reply.Record.Plan, &committed) ||
		!reflect.DeepEqual(reply.ReturnedPlan, &committed) {
		t.Fatalf("reply %+v does not publish the exact committed plan %+v as closed", reply, committed)
	}
	receipt := slices.IndexFunc(snapshot.Trace, func(step modelruntime.Step) bool {
		return step.Kind == "provider" && step.Name == uc02SaveSite
	})
	publication := slices.IndexFunc(snapshot.Trace, func(step modelruntime.Step) bool {
		return step.Kind == "action" && step.Name == "SysengUC02Save::SaveAndReturn::returnSavedPlan"
	})
	if receipt < 0 || publication <= receipt {
		t.Fatalf("commit receipt must precede publication, trace %+v", snapshot.Trace)
	}
}

func TestVCUC0210(t *testing.T) {
	t.Run("save and return", func(t *testing.T) {
		var committed []broker.ImplementationPlan
		instance := uc02Open(t, func(_ context.Context, active broker.RequestEvidence, plan broker.ImplementationPlan) (broker.StoreReceipt, error) {
			if active.RequestId != "R7" || active.CallerId != "agent" || active.Closed || len(plan.Tasks) == 0 {
				t.Fatalf("unexpected proposed commit %+v for %+v", plan, active)
			}
			committed = append(committed, plan)
			return broker.StoreReceipt{Committed: true}, nil
		})
		result, err := instance.SendStartPlanning(context.Background(), uc02SaveRequest())
		reply := uc02Reply(t, result, err, "closed", "plan", "agent")
		if len(committed) != 1 {
			t.Fatalf("commit count %d, want one", len(committed))
		}
		uc02CheckPublication(t, result, reply, committed[0])
	})
}

func TestUC02AuthorizedSaveRetry(t *testing.T) {
	ctx := context.Background()
	if _, err := component.NewPlanningRequest(nil, nil); err == nil {
		t.Fatal("expected missing provider binding to fail before invocation")
	}
	var attempts []broker.ImplementationPlan
	instance := uc02Open(t, func(_ context.Context, _ broker.RequestEvidence, plan broker.ImplementationPlan) (broker.StoreReceipt, error) {
		attempts = append(attempts, plan)
		return broker.StoreReceipt{Committed: len(attempts) == 2}, nil
	})
	request := uc02SaveRequest()
	blocker := "store unavailable"
	request.Observations.SaveBlocker = &blocker
	failed, err := instance.SendStartPlanning(ctx, request)
	blocked := uc02Reply(t, failed, err, "awaitingSave", "saveBlocker", "agent")
	if len(attempts) != 1 || blocked.ReturnedPlan != nil {
		t.Fatalf("failed receipt published a plan or repeated the commit: %+v", blocked)
	}
	retry := contracts.ContinuePlanning{RequestId: "R7", CallerId: "different caller", Observations: request.Observations}
	refused, err := instance.SendContinuePlanning(ctx, retry)
	uc02Reply(t, refused, err, "awaitingSave", "refused", "different caller")
	if len(attempts) != 1 {
		t.Fatal("foreign request reached the store")
	}
	retry.CallerId = "agent"
	retry.Observations.SaveSucceeded = false
	saved, err := instance.SendContinuePlanning(ctx, retry)
	plan := uc02Reply(t, saved, err, "closed", "plan", "agent")
	if len(attempts) != 2 || !reflect.DeepEqual(attempts[0], attempts[1]) {
		t.Fatalf("retry did not use the retained candidate: %+v", attempts)
	}
	saved.Trace = saved.Trace[len(refused.Trace):]
	uc02CheckPublication(t, saved, plan, attempts[1])
	closed, err := instance.SendContinuePlanning(ctx, retry)
	uc02Reply(t, closed, err, "closed", "refused", "agent")
	if len(attempts) != 2 {
		t.Fatal("closed request reached the store")
	}
}
