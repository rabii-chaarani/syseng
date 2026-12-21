package modeladapter

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// EarlySimulationRunner reports only independently observed native execution
// facts. ModelAdapter does not infer entry or terminal evidence from a request.
type EarlySimulationRunner interface {
	LaunchEarlySimulation(context.Context, contracts.EarlySimulationRunnerLaunch) (*contracts.EarlySimulationRunnerStart, error)
	ObserveEarlySimulation(context.Context, contracts.UC01EarlyStart) (*contracts.UC01EarlyTerminal, error)
}

func (a *Adapter) launchEarlySimulation(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	launch := call.EarlySimulationLaunch
	if call.Exchange == nil || strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" ||
		launch == nil || call.EarlySimulationRun != nil || !validEarlyRunnerLaunch(call, *launch) {
		return blocked(call.Scope, "early simulation launch does not bind an exact accepted scenario and exchange")
	}
	if a.EarlySimulationRunner == nil {
		return blocked(call.Scope, "qualified early simulation runner is unavailable")
	}
	invocation := call.Exchange.InvocationId
	if a.earlyLaunchAttempts == nil {
		a.earlyLaunchAttempts = make(map[string]struct{})
	}
	if _, used := a.earlyLaunchAttempts[invocation]; used {
		return blocked(call.Scope, "early simulation invocation already consumed its launch entry")
	}
	// Record the attempt before calling the runner. An error or missing reply
	// can leave entry unknown, and cannot safely authorize a second dispatch.
	a.earlyLaunchAttempts[invocation] = struct{}{}
	start, err := a.EarlySimulationRunner.LaunchEarlySimulation(ctx, *launch)
	if err != nil {
		return blocked(call.Scope, fmt.Sprintf("early simulation start was not established: %v", err))
	}
	if start == nil || !validEarlyRunnerStart(call, *launch, *start) {
		return blocked(call.Scope, "early simulation runner returned no correlated observed start")
	}
	key := earlyRunKey(start.Run)
	if previous, exists := a.earlyRuns[key]; exists && previous != *start {
		return blocked(call.Scope, "early simulation run identity conflicts with prior observed evidence")
	}
	a.earlyRuns[key] = *start
	return contracts.ModelEvidenceResult{Scope: call.Scope, EarlySimulationStart: start}
}

func (a *Adapter) observeEarlySimulation(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	run := call.EarlySimulationRun
	if call.Exchange == nil || strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" ||
		run == nil || call.EarlySimulationLaunch != nil || !validEarlyRun(*run) {
		return blocked(call.Scope, "early simulation terminal lookup does not bind an exact observed run and exchange")
	}
	if a.EarlySimulationRunner == nil {
		return blocked(call.Scope, "qualified early simulation runner is unavailable")
	}
	observed, exists := a.earlyRuns[earlyRunKey(*run)]
	if !exists || observed.Run != *run || observed.Model.Scope != call.Scope || observed.Model.ModelEntry != call.ModelEntry {
		return blocked(call.Scope, "early simulation terminal lookup has no matching observed start")
	}
	terminal, err := a.EarlySimulationRunner.ObserveEarlySimulation(ctx, *run)
	if err != nil {
		return blocked(call.Scope, fmt.Sprintf("early simulation terminal evidence is unavailable: %v", err))
	}
	if terminal == nil || terminal.Run != *run || !validEarlyExecutionState(terminal.Disposition) {
		return blocked(call.Scope, "early simulation runner returned no correlated terminal observation")
	}
	return contracts.ModelEvidenceResult{Scope: call.Scope, EarlySimulationTerminal: terminal}
}

func validEarlyRunnerLaunch(call contracts.ModelEvidenceCall, launch contracts.EarlySimulationRunnerLaunch) bool {
	if !validEarlyTarget(launch.Target) || strings.TrimSpace(call.ModelEntry) == "" || launch.ExecutableScenario == nil {
		return false
	}
	verified := launch.ExecutableScenario
	base := verified.Terms.Base
	return launch.AgreedScenario.ScenarioName == launch.Target.ScenarioId &&
		verified.Revision == launch.Target.Revision && verified.Terms.Request.ScenarioName == launch.Target.ScenarioId &&
		reflect.DeepEqual(verified.Terms.Request, launch.AgreedScenario) &&
		base.Scope == call.Scope && base.ModelEntry == call.ModelEntry
}

func validEarlyRunnerStart(call contracts.ModelEvidenceCall, launch contracts.EarlySimulationRunnerLaunch, start contracts.EarlySimulationRunnerStart) bool {
	return validEarlyRun(start.Run) && start.Run.Target == launch.Target && start.Model.Scope == call.Scope &&
		start.Model.ModelEntry == call.ModelEntry && start.Model == launch.ExecutableScenario.Terms.Base &&
		reflect.DeepEqual(start.ObservedClosure, launch.ExecutableScenario)
}

func validEarlyRun(run contracts.UC01EarlyStart) bool {
	return validEarlyTarget(run.Target) && strings.TrimSpace(run.RunId) != ""
}

func validEarlyTarget(target contracts.UC01EarlyTarget) bool {
	return strings.TrimSpace(target.AttemptId) != "" && strings.TrimSpace(target.Revision.StageName) != "" &&
		strings.TrimSpace(target.Revision.RevisionKey) != "" && strings.TrimSpace(target.Revision.Fingerprint) != "" &&
		strings.TrimSpace(target.ScenarioId) != ""
}

func validEarlyExecutionState(state contracts.UC01ExecutionState) bool {
	switch state {
	case contracts.UC01ExecutionStateCompleted, contracts.UC01ExecutionStateFailed,
		contracts.UC01ExecutionStateTimedOut, contracts.UC01ExecutionStateUnavailable:
		return true
	default:
		return false
	}
}

func earlyRunKey(run contracts.UC01EarlyStart) string {
	return run.Target.AttemptId + "\x00" + run.RunId
}
