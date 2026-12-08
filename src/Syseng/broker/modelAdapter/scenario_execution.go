package modeladapter

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type scenarioExecutionReceipt struct {
	exchange contracts.EvidenceExchange
	result   *contracts.ModelEvidenceResult
}

func (a *Adapter) exercise(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	if err := ctx.Err(); err != nil {
		return scenarioExecutionFailure(call.Scope, err.Error())
	}

	state := a.scenarioState()
	prepared, replay, err := state.claimScenarioExecution(call)
	if err != nil {
		return scenarioExecutionFailure(call.Scope, err.Error())
	}
	if replay != nil {
		return *replay
	}
	if a.ScenarioWorker == nil {
		result := scenarioLaunchRefusal(call.Scope, "qualified native scenario execution is unavailable")
		state.retainScenarioExecution(*call.PreparedBindingId, result)
		return result
	}
	if len(prepared.sources) == 0 {
		result := scenarioExecutionFailure(call.Scope, "native scenario preparation has no immutable source evidence")
		state.retainScenarioExecution(*call.PreparedBindingId, result)
		return result
	}

	binding, launch, cancel, err := nativeScenarioCommands(call, prepared)
	result := scenarioExecutionFailure(call.Scope, "native scenario execution could not establish a terminal outcome")
	received := false
	var evidenceErr error
	if err == nil {
		err = a.ScenarioWorker.RunScenario(ctx, launch, cancel, func(stdout io.Reader) error {
			if received {
				evidenceErr = errors.New("native scenario attempted to deliver a second evidence stream")
				return evidenceErr
			}
			received = true
			result, evidenceErr = readNativeScenarioExecution(stdout, call.Scope, binding)
			return evidenceErr
		})
	}
	if err == nil {
		err = evidenceErr
	}
	if err != nil {
		var refusal *ScenarioLaunchRefusal
		if !received && errors.As(err, &refusal) && refusal != nil && strings.TrimSpace(refusal.Reason) != "" {
			result = scenarioLaunchRefusal(call.Scope, refusal.Reason)
		} else {
			result = scenarioExecutionFailure(call.Scope, err.Error())
		}
	}
	state.retainScenarioExecution(*call.PreparedBindingId, result)
	return result
}

func (state *scenarioAdapterState) claimScenarioExecution(call contracts.ModelEvidenceCall) (preparedScenario, *contracts.ModelEvidenceResult, error) {
	if call.PreparedBindingId == nil || call.Scenario == nil || call.Exchange == nil ||
		strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return preparedScenario{}, nil, errors.New("exercise requires an exact prepared scenario binding and exchange")
	}
	state.mu.Lock()
	defer state.mu.Unlock()

	id := *call.PreparedBindingId
	prepared, found := state.preparationsByID[id]
	record := state.preparationsByInvocation[call.Exchange.InvocationId]
	if !found || prepared.exchange.InvocationId != call.Exchange.InvocationId ||
		prepared.exchange.RequestId == call.Exchange.RequestId ||
		state.selections[call.Exchange.InvocationId].exchange.RequestId == call.Exchange.RequestId ||
		prepared.scope != call.Scope || prepared.modelEntry != call.ModelEntry ||
		record.request.scenario.ModelKey != call.Scenario.ModelKey ||
		record.request.scenario.ScenarioKey != call.Scenario.ScenarioKey ||
		!slices.Equal(record.request.scenario.SuppliedInputs, call.Scenario.SuppliedInputs) ||
		call.FeatureSelection != nil || call.TraceSelection != nil || call.TraceActions != nil {
		return preparedScenario{}, nil, errors.New("exercise does not match the exact bound scenario preparation")
	}

	if previous, exists := state.executionsByBinding[id]; exists {
		if previous.exchange != *call.Exchange || previous.result == nil {
			return preparedScenario{}, nil, errors.New("prepared scenario has already been consumed")
		}
		replay := copyScenarioExecution(*previous.result)
		return preparedScenario{}, &replay, nil
	}
	if state.executionsByBinding == nil {
		state.executionsByBinding = make(map[string]scenarioExecutionReceipt)
	}
	state.executionsByBinding[id] = scenarioExecutionReceipt{exchange: *call.Exchange}
	consumed := prepared
	consumed.sources = nil
	consumed.inputs = nil
	state.preparationsByID[id] = consumed
	return prepared, nil, nil
}

func (state *scenarioAdapterState) retainScenarioExecution(id string, result contracts.ModelEvidenceResult) {
	state.mu.Lock()
	defer state.mu.Unlock()
	receipt := state.executionsByBinding[id]
	copied := copyScenarioExecution(result)
	receipt.result = &copied
	state.executionsByBinding[id] = receipt
}

func copyScenarioExecution(result contracts.ModelEvidenceResult) contracts.ModelEvidenceResult {
	result.Blocker = cloneStringPointer(result.Blocker)
	if result.Observations != nil {
		observations := *result.Observations
		observations.ActionOrder = slices.Clone(observations.ActionOrder)
		observations.StateChanges = slices.Clone(observations.StateChanges)
		observations.Outputs = slices.Clone(observations.Outputs)
		result.Observations = &observations
	}
	return result
}

func scenarioExecutionFailure(scope contracts.EvidenceScope, reason string) contracts.ModelEvidenceResult {
	result := blocked(scope, reason)
	result.ScenarioExecutionStatus = contracts.ScenarioExecutionStatusUnestablished
	return result
}

func scenarioLaunchRefusal(scope contracts.EvidenceScope, reason string) contracts.ModelEvidenceResult {
	result := blocked(scope, reason)
	result.ScenarioExecutionStatus = contracts.ScenarioExecutionStatusNotStarted
	return result
}
