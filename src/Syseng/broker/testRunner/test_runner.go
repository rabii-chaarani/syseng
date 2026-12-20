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

			var result contracts.RunnerObservation
			if !completeTarget(target) {
				cause := "verification target is incomplete"
				result.LaunchCause = &cause
			} else if execute == nil {
				cause := "trusted execution peer is unavailable"
				result.LaunchCause = &cause
			} else {
				target.Functions = slices.Clone(target.Functions)
				result = retainObservation(execute(ctx, target))
			}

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
