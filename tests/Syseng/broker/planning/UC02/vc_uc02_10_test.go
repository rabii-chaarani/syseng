// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	component "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/workflow"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const uc02SaveSite = "SysengUC02Save::SaveAndReturn::saveCandidate"

type typedSaveInput = workflow.SysengUC02SaveSaveAndReturnSaveCandidateProviderInput
type typedSaveOutput = workflow.SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput

func uc02Start(t *testing.T, providers modelruntime.Providers) *component.PlanningRequest {
	t.Helper()
	instance, err := component.NewPlanningRequest(nil, providers)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := instance.Start(context.Background())
	if err != nil || snapshot.State != "awaitingSubmission" {
		t.Fatalf("start state=%s error=%v", snapshot.State, err)
	}
	return instance
}

func uc02Open(t *testing.T, callback func(context.Context, typedSaveInput) (typedSaveOutput, error)) *component.PlanningRequest {
	t.Helper()
	site, provider := workflow.BindSysengUC02SaveSaveAndReturnSaveCandidateProvider(callback)
	if site != uc02SaveSite || provider == nil {
		t.Fatalf("generated binding site=%q has provider=%t", site, provider != nil)
	}
	return uc02Start(t, modelruntime.Providers{site: provider})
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
		var committed []broker.RequestEvidence
		instance := uc02Open(t, func(_ context.Context, input typedSaveInput) (typedSaveOutput, error) {
			if input.ActiveRecord.RequestId != "R7" || input.ActiveRecord.CallerId != "agent" ||
				input.ActiveRecord.Closed || len(input.ToSave.Tasks) == 0 {
				t.Fatalf("unexpected proposed commit %+v", input)
			}
			committed = append(committed, input.CompletedRecord)
			return typedSaveOutput{Stored: broker.StoreReceipt{Committed: true}}, nil
		})
		result, err := instance.SendStartPlanning(context.Background(), uc02SaveRequest())
		reply := uc02Reply(t, result, err, "closed", "plan", "agent")
		if len(committed) != 1 || committed[0].Plan == nil || !reflect.DeepEqual(reply.Record, &committed[0]) {
			t.Fatalf("expected one exact committed record, got %+v and reply %+v", committed, reply)
		}
		uc02CheckPublication(t, result, reply, *committed[0].Plan)
	})
}

func TestUC02AuthorizedSaveRetry(t *testing.T) {
	ctx := context.Background()
	actual, fallback := "database transaction aborted", "stale modeled blocker"
	var attempts []broker.RequestEvidence
	instance := uc02Open(t, func(_ context.Context, input typedSaveInput) (typedSaveOutput, error) {
		active, completed := input.ActiveRecord, input.CompletedRecord
		if active.RequestId != "R7" || active.CallerId != "agent" || active.Closed ||
			completed.RequestId != active.RequestId || completed.CallerId != active.CallerId ||
			!completed.Closed || !reflect.DeepEqual(completed.Plan, &input.ToSave) ||
			!reflect.DeepEqual(completed.ScenarioSelections, active.ScenarioSelections) ||
			!reflect.DeepEqual(completed.RulesUsed, active.RulesUsed) ||
			completed.ModelRevision != active.ModelRevision || len(completed.UnresolvedSelections) != 0 ||
			len(input.ToSave.Tasks) == 0 {
			t.Fatalf("unexpected completed record %+v from %+v", completed, input)
		}
		if input.ModeledReceipt.Blocker == nil || *input.ModeledReceipt.Blocker != fallback {
			t.Fatalf("controlled source record %+v did not contain stale modeled input", input.ModeledReceipt)
		}
		attempts = append(attempts, completed)
		if len(attempts) == 1 {
			if !input.ModeledReceipt.Committed {
				t.Fatalf("first modeled attempt should falsely claim success")
			}
			return typedSaveOutput{Stored: broker.StoreReceipt{Blocker: &actual}}, nil
		}
		if input.ModeledReceipt.Committed {
			t.Fatalf("retry modeled attempt should falsely claim failure")
		}
		return typedSaveOutput{Stored: broker.StoreReceipt{Committed: true}}, nil
	})

	request := uc02SaveRequest()
	request.Observations.SaveBlocker = &fallback
	failed, err := instance.SendStartPlanning(ctx, request)
	reply := uc02Reply(t, failed, err, "awaitingSave", "saveBlocker", "agent")
	if len(attempts) != 1 || reply.ReturnedPlan != nil || reply.Record == nil ||
		reply.Record.Closed || !reflect.DeepEqual(reply.Record.Plan, attempts[0].Plan) ||
		!slices.Equal(reply.Details, []string{actual}) {
		t.Fatalf("blocker did not keep the original private candidate and exact reason: %+v", reply)
	}

	retry := contracts.ContinuePlanning{RequestId: request.Observations.AllocatedId, CallerId: "foreign", Observations: request.Observations}
	refused, err := instance.SendContinuePlanning(ctx, retry)
	uc02Reply(t, refused, err, "awaitingSave", "refused", "foreign")
	if len(attempts) != 1 {
		t.Fatalf("foreign caller reached the store")
	}

	retry.CallerId = "agent"
	retry.Observations.SaveSucceeded = false
	saved, err := instance.SendContinuePlanning(ctx, retry)
	published := uc02Reply(t, saved, err, "closed", "plan", "agent")
	if len(attempts) != 2 || !reflect.DeepEqual(attempts[0], attempts[1]) ||
		!reflect.DeepEqual(published.Record, &attempts[1]) {
		t.Fatalf("retry did not save the exact same completed record: %+v", attempts)
	}
	saved.Trace = saved.Trace[len(refused.Trace):]
	uc02CheckPublication(t, saved, published, *attempts[1].Plan)
	var actions []string
	for _, step := range saved.Trace {
		if suffix, ok := strings.CutPrefix(step.Name, "SysengUC02Save::SaveAndReturn::"); step.Kind == "action" && ok {
			actions = append(actions, suffix)
		}
	}
	if expected := []string{"saveCandidate", "returnSavedPlan", "closeRequest"}; !slices.Equal(actions, expected) {
		t.Fatalf("save order %v, want %v", actions, expected)
	}

	closed, err := instance.SendContinuePlanning(ctx, retry)
	uc02Reply(t, closed, err, "closed", "refused", "agent")
	if len(attempts) != 2 {
		t.Fatalf("closed ID reached the store")
	}
}

func TestUC02SaveOptionalBlockerAbsent(t *testing.T) {
	fallback := "stale modeled blocker"
	instance := uc02Open(t, func(context.Context, typedSaveInput) (typedSaveOutput, error) {
		return typedSaveOutput{Stored: broker.StoreReceipt{Committed: false, Blocker: nil}}, nil
	})
	request := uc02SaveRequest()
	request.Observations.SaveBlocker = &fallback
	snapshot, err := instance.SendStartPlanning(context.Background(), request)
	reply := uc02Reply(t, snapshot, err, "awaitingSave", "saveBlocker", "agent")
	if len(reply.Details) != 0 || reply.ReturnedPlan != nil || reply.Record == nil || reply.Record.Closed || reply.Record.Plan == nil {
		t.Fatalf("optional blocker absence was replaced or the candidate was lost: %+v", reply)
	}
}

func TestUC02SaveRejectsMissingOrUncorrelatedReceipt(t *testing.T) {
	ctx := context.Background()
	if instance, err := component.NewPlanningRequest(nil, nil); err == nil || instance != nil ||
		!strings.Contains(err.Error(), uc02SaveSite) {
		t.Fatalf("missing provider was not rejected before start: %v", err)
	}

	for _, probe := range []struct {
		name     string
		provider modelruntime.Provider
	}{
		{"absent output", func(context.Context, modelvalue.Slots) (modelvalue.Slots, error) {
			return nil, nil
		}},
		{"invalid receipt type", func(context.Context, modelvalue.Slots) (modelvalue.Slots, error) {
			return modelvalue.Slots{"stored": true}, nil
		}},
		{"uncorrelated receipt", func(context.Context, modelvalue.Slots) (modelvalue.Slots, error) {
			return nil, errors.New("receipt does not match the selected update")
		}},
	} {
		t.Run(probe.name, func(t *testing.T) {
			instance := uc02Start(t, modelruntime.Providers{uc02SaveSite: probe.provider})
			snapshot, err := instance.SendStartPlanning(ctx, uc02SaveRequest())
			if err == nil || snapshot.Accepted || snapshot.State != "awaitingSubmission" ||
				snapshot.Slots["lastAccepted"] != nil || snapshot.Slots["latestReply"] != nil {
				t.Fatalf("questionable result was accepted: snapshot=%+v error=%v", snapshot, err)
			}
		})
	}
}

func TestUC02SaveRejectsContradictoryReceipt(t *testing.T) {
	ctx := context.Background()
	blocker := "database transaction aborted"
	attempt := 0
	instance := uc02Open(t, func(context.Context, typedSaveInput) (typedSaveOutput, error) {
		attempt++
		return typedSaveOutput{Stored: broker.StoreReceipt{Committed: attempt == 2, Blocker: &blocker}}, nil
	})
	request := uc02SaveRequest()
	first, err := instance.SendStartPlanning(ctx, request)
	expected := uc02Reply(t, first, err, "awaitingSave", "saveBlocker", "agent")
	retry := contracts.ContinuePlanning{RequestId: "R7", CallerId: "agent", Observations: request.Observations}
	contradictory, err := instance.SendContinuePlanning(ctx, retry)
	got := uc02Reply(t, contradictory, err, "awaitingSave", "refused", "agent")
	preserved, err := modelvalue.ToGo[contracts.PlanningCallResult](contradictory.Slots["lastAccepted"], nil)
	if err != nil || got.ReturnedPlan != nil || got.Record != nil || !reflect.DeepEqual(preserved, expected) {
		t.Fatalf("contradictory receipt was accepted: reply=%+v accepted=%+v error=%v", got, preserved, err)
	}
}
