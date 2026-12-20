package testRunner

import (
	"context"
	"slices"
	"strings"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Run forwards selected checks to the trusted execution peer and returns its evidence unchanged.
func Run(ctx context.Context, port contracts.VerificationExecutionPort, execute func(context.Context, contracts.VerificationTarget) contracts.RunnerObservation) {
	for {
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case target, ok := <-port.Target:
			if !ok || ctx.Err() != nil {
				return
			}

			result := executeTarget(ctx, target, execute)
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case port.Result <- result:
			}
		}
	}
}

func executeTarget(ctx context.Context, target contracts.VerificationTarget, execute func(context.Context, contracts.VerificationTarget) contracts.RunnerObservation) contracts.RunnerObservation {
	if !completeTarget(target) {
		return contracts.RunnerObservation{LaunchCause: new("verification target is incomplete")}
	}
	if execute == nil {
		return contracts.RunnerObservation{LaunchCause: new("trusted execution peer is unavailable")}
	}
	target.Functions = slices.Clone(target.Functions)
	return retainObservation(execute(ctx, target))
}

func completeTarget(target contracts.VerificationTarget) bool {
	for _, field := range []string{target.CaseId, target.ModelRevision, target.Criteria, target.CheckId, target.BuildId} {
		if strings.TrimSpace(field) == "" {
			return false
		}
	}
	return len(target.Functions) > 0 && !slices.ContainsFunc(target.Functions, func(name string) bool { return strings.TrimSpace(name) == "" })
}

func retainObservation(result contracts.RunnerObservation) contracts.RunnerObservation {
	result.LaunchObservations = slices.Clone(result.LaunchObservations)
	if result.LaunchCause != nil {
		result.LaunchCause = new(*result.LaunchCause)
	}
	if result.Ended != nil {
		ended := *result.Ended
		ended.Observations = slices.Clone(ended.Observations)
		if ended.ActualBuild != nil {
			ended.ActualBuild = new(*ended.ActualBuild)
		}
		result.Ended = &ended
	}
	return result
}
