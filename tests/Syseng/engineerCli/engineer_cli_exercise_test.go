package engineerCli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestRunExerciseScenarioRequiresOptIn(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_EXERCISE", "")
	requests := make(chan contracts.EngineerCall, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- contracts.ScenarioExerciseReply{}
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

	err := engineercli.Run(context.Background(), []string{"exercise", "--model-key", "model-42", "--scenario-key", "slow"}, peer, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "exercise command is disabled") {
		t.Fatalf("Run error = %v, want disabled exercise command", err)
	}
	if len(requests) != 0 {
		t.Fatalf("workflow dispatches = %d, want 0", len(requests))
	}
}

func TestRunExerciseScenarioForwardsInputsAndPartialReply(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_EXERCISE", "1")
	reason := "execution interrupted"
	want := contracts.ScenarioExerciseReply{
		Outcome: contracts.ScenarioOutcomeInterrupted,
		Reason:  &reason,
		Observations: &brokercontracts.RunObservations{
			ActionOrder: []string{"begin"},
		},
	}
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- want
	requests := make(chan contracts.EngineerCall, 1)
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
	args := []string{
		"exercise", "--model-key", "model-42", "--scenario-key", "slow",
		"--input", "speed=slow", "--input", "mode=timed", "--input", "speed=slow",
	}
	var output bytes.Buffer

	if err := engineercli.Run(context.Background(), args, peer, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	var dispatched contracts.EngineerCall
	select {
	case dispatched = <-requests:
	default:
		t.Fatal("Run returned without dispatching the exercise request")
	}
	request, ok := dispatched.(contracts.ExerciseScenario)
	if !ok {
		t.Fatalf("dispatched request = %T, want contracts.ExerciseScenario", dispatched)
	}
	if request.ModelKey != "model-42" || request.ScenarioKey != "slow" {
		t.Fatalf("request identifiers = (%q, %q), want (model-42, slow)", request.ModelKey, request.ScenarioKey)
	}
	if got, wantInputs := request.SuppliedInputs, []string{"speed=slow", "mode=timed", "speed=slow"}; len(got) != len(wantInputs) {
		t.Fatalf("request inputs = %#v, want %#v", got, wantInputs)
	} else {
		for i := range wantInputs {
			if got[i] != wantInputs[i] {
				t.Fatalf("request inputs = %#v, want %#v", got, wantInputs)
			}
		}
	}
	var rendered contracts.ScenarioExerciseReply
	if err := json.Unmarshal(output.Bytes(), &rendered); err != nil {
		t.Fatalf("decode rendered scenario reply: %v", err)
	}
	if rendered.Outcome != want.Outcome || rendered.Reason == nil || *rendered.Reason != reason || rendered.Observations == nil {
		t.Fatalf("rendered reply = %#v, want outcome, reason, and partial observations %#v", rendered, want)
	}
	if got, wantActions := rendered.Observations.ActionOrder, []string{"begin"}; len(got) != len(wantActions) || got[0] != wantActions[0] {
		t.Fatalf("rendered partial action order = %#v, want %#v", got, wantActions)
	}
}

func TestRunExerciseScenarioRequiresIdentifiers(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_EXERCISE", "1")
	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "model key", args: []string{"exercise", "--scenario-key", "slow"}, wantErr: "requires --model-key and --scenario-key"},
		{name: "scenario key", args: []string{"exercise", "--model-key", "model-42"}, wantErr: "requires --model-key and --scenario-key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := make(chan contracts.EngineerCall, 1)
			replies := make(chan contracts.WorkflowReply, 1)
			replies <- contracts.ScenarioExerciseReply{}
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
			err := engineercli.Run(context.Background(), tc.args, peer, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Run error = %v, want %q", err, tc.wantErr)
			}
			if len(requests) != 0 {
				t.Fatalf("workflow dispatches = %d, want 0", len(requests))
			}
		})
	}
}

func TestRunExerciseScenarioRejectsWrongReplyType(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_EXERCISE", "1")
	requests := make(chan contracts.EngineerCall, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- contracts.InvestigationReply{}
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

	err := engineercli.Run(context.Background(), []string{"exercise", "--model-key", "model-42", "--scenario-key", "slow"}, peer, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unexpected engineer workflow reply type") {
		t.Fatalf("Run error = %v, want unexpected reply type", err)
	}
	select {
	case dispatched := <-requests:
		if _, ok := dispatched.(contracts.ExerciseScenario); !ok {
			t.Fatal("Run dispatched a non-exercise request")
		}
	default:
		t.Fatal("Run returned without dispatching the exercise request")
	}
}

func TestRunExerciseScenarioHonorsCancellationWhileWaiting(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_EXERCISE", "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	requests := make(chan contracts.EngineerCall)
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: make(chan contracts.WorkflowReply)}
	done := make(chan error, 1)
	go func() {
		done <- engineercli.Run(ctx, []string{"exercise", "--model-key", "model-42", "--scenario-key", "slow"}, peer, &bytes.Buffer{})
	}()

	select {
	case request := <-requests:
		if _, ok := request.(contracts.ExerciseScenario); !ok {
			t.Fatalf("dispatched request = %T, want contracts.ExerciseScenario", request)
		}
	case err := <-done:
		t.Fatalf("Run returned before dispatch: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not dispatch before cancellation")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run error = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancellation")
	}
}
