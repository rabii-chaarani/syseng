package testRunner_test

import (
	"context"
	"testing"

	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	runner "github.com/rabii-chaarani/syseng/src/Syseng/broker/testRunner"
)

func checkTarget() ports.VerificationTarget {
	return ports.VerificationTarget{CaseId: "case", ModelRevision: "revision", Criteria: "exit zero", CheckId: "check", Functions: []string{"A", "B"}, BuildId: "build"}
}

func runTarget(t *testing.T, target ports.VerificationTarget, execute func(context.Context, ports.VerificationTarget) ports.RunnerObservation) ports.RunnerObservation {
	t.Helper()
	requests := make(chan ports.VerificationTarget, 1)
	results := make(chan ports.RunnerObservation, 1)
	requests <- target
	close(requests)
	runner.Run(t.Context(), ports.VerificationExecutionPort{Target: requests, Result: results}, execute)
	if len(results) != 1 {
		t.Fatal("expected one observation")
	}
	return <-results
}

func TestRunnerTargetRequiresCompleteResolution(t *testing.T) {
	for name, edit := range map[string]func(*ports.VerificationTarget){
		"case":      func(v *ports.VerificationTarget) { v.CaseId = "" },
		"model":     func(v *ports.VerificationTarget) { v.ModelRevision = " " },
		"criteria":  func(v *ports.VerificationTarget) { v.Criteria = "" },
		"check":     func(v *ports.VerificationTarget) { v.CheckId = " " },
		"functions": func(v *ports.VerificationTarget) { v.Functions = nil },
		"function":  func(v *ports.VerificationTarget) { v.Functions[1] = " " },
		"build":     func(v *ports.VerificationTarget) { v.BuildId = "" },
	} {
		t.Run(name, func(t *testing.T) {
			target := checkTarget()
			edit(&target)
			called := false
			got := runTarget(t, target, func(context.Context, ports.VerificationTarget) ports.RunnerObservation {
				called = true
				return ports.RunnerObservation{}
			})
			if called || got.LaunchCause == nil || got.Ended != nil {
				t.Fatalf("incomplete target launched=%t observation=%+v", called, got)
			}
		})
	}
}

func TestRunnerTargetAndEvidenceHaveSeparateOwnership(t *testing.T) {
	target := checkTarget()
	build := target.BuildId
	result := ports.RunnerObservation{LaunchObservations: []string{"started"}, Ended: &ports.EndedExecution{Termination: "interrupted", ActualBuild: &build, Observations: []string{"first", "first"}}}
	got := runTarget(t, target, func(_ context.Context, v ports.VerificationTarget) ports.RunnerObservation {
		v.Functions[0] = "other"
		return result
	})
	build = "other"
	result.Ended.Termination = "complete"
	result.LaunchObservations[0] = "other"
	result.Ended.Observations[0] = "other"
	if target.Functions[0] != "A" || got.Ended == nil || got.Ended.ActualBuild == nil || *got.Ended.ActualBuild != "build" || got.Ended.Termination != "interrupted" || got.LaunchObservations[0] != "started" || got.Ended.Observations[0] != "first" {
		t.Fatal("execution peer retained mutable invocation data")
	}
}
