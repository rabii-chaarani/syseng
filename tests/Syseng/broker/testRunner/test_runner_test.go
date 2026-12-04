package testRunner_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	testRunner "github.com/rabii-chaarani/syseng/src/Syseng/broker/testRunner"
)

func TestRunPassesSelectedTargetAndPreservesRecordedExecution(t *testing.T) {
	target := contracts.VerificationTarget{
		CaseId: "UC10-05", ModelRevision: "model-revision-9", Criteria: "two ordered observations and exit 0",
		CheckId: "registered-check-12", Functions: []string{"Primary.run", "Helper.verify"}, BuildId: "selected-build-4",
	}
	actualBuild := "actual-build-4"
	peerResult := contracts.RunnerObservation{
		LaunchObservations: []string{"registry: registered-check-12", "process: started"},
		Ended: &contracts.EndedExecution{
			ActualBuild: &actualBuild, Termination: "timeout",
			Observations: []string{"stdout: first", "stderr: second", "process: stopped"},
		},
	}

	gotTarget, gotResult := executeOnce(t, target, peerResult)
	if !reflect.DeepEqual(gotTarget, target) {
		t.Fatalf("trusted execution target = %#v, want selected target %#v", gotTarget, target)
	}
	if !reflect.DeepEqual(gotResult, peerResult) {
		t.Fatalf("runner result = %#v, want recorded peer evidence %#v", gotResult, peerResult)
	}
}

func TestRunKeepsDeniedOrUnresolvedLaunchScopedWithoutExecutionEvidence(t *testing.T) {
	target := contracts.VerificationTarget{
		CaseId: "UC10-06", ModelRevision: "model-revision-10", Criteria: "registered check is launchable",
		CheckId: "registered-check-13", Functions: []string{"Primary.run"}, BuildId: "selected-build-5",
	}
	for _, cause := range []string{"launch denied by policy", "registered check is unresolved"} {
		t.Run(cause, func(t *testing.T) {
			peerResult := contracts.RunnerObservation{
				LaunchCause:        &cause,
				LaunchObservations: []string{"check lookup: " + cause},
			}
			gotTarget, gotResult := executeOnce(t, target, peerResult)
			if !reflect.DeepEqual(gotTarget, target) {
				t.Fatalf("trusted execution target = %#v, want selected target %#v", gotTarget, target)
			}
			if gotResult.LaunchCause == nil || *gotResult.LaunchCause != cause {
				t.Fatalf("launch cause = %v, want %q", gotResult.LaunchCause, cause)
			}
			if gotResult.Ended != nil {
				t.Fatalf("launch refusal synthesized execution evidence: %#v", gotResult.Ended)
			}
			if !reflect.DeepEqual(gotResult.LaunchObservations, peerResult.LaunchObservations) {
				t.Fatalf("launch observations = %v, want %v", gotResult.LaunchObservations, peerResult.LaunchObservations)
			}
		})
	}
}

func executeOnce(t *testing.T, target contracts.VerificationTarget, peerResult contracts.RunnerObservation) (contracts.VerificationTarget, contracts.RunnerObservation) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	targets := make(chan contracts.VerificationTarget)
	results := make(chan contracts.RunnerObservation)
	peerTargets := make(chan contracts.VerificationTarget, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		testRunner.Run(ctx, contracts.VerificationExecutionPort{Target: targets, Result: results}, func(_ context.Context, target contracts.VerificationTarget) contracts.RunnerObservation {
			peerTargets <- target
			return peerResult
		})
	}()

	select {
	case targets <- target:
	case <-ctx.Done():
		t.Fatalf("send selected verification target: %v", ctx.Err())
	}
	var gotTarget contracts.VerificationTarget
	select {
	case gotTarget = <-peerTargets:
	case <-ctx.Done():
		t.Fatalf("trusted execution peer did not receive target: %v", ctx.Err())
	}
	var gotResult contracts.RunnerObservation
	select {
	case gotResult = <-results:
	case <-ctx.Done():
		t.Fatalf("runner did not return typed observation: %v", ctx.Err())
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("test runner did not stop after cancellation")
	}
	return gotTarget, gotResult
}
