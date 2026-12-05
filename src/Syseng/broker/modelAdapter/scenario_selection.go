package modeladapter

import (
	"context"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) resolveExerciseModel(ctx context.Context, call *contracts.ScenarioModelResolutionCall) *contracts.ModelSelectionResolutionResult {
	result := &contracts.ModelSelectionResolutionResult{}
	if call == nil {
		result.Blocker = stringPointer("exercise model resolution call is required")
		return result
	}
	result.Exchange = call.Exchange
	if err := ctx.Err(); err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	if reason := a.validateExerciseModelCall(call); reason != "" {
		result.Blocker = &reason
		return result
	}
	bound, err := a.resolveExerciseModelBinding(call)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	result.Bound = bound
	return result
}

func (a *Adapter) resolveExerciseModelBinding(call *contracts.ScenarioModelResolutionCall) (*contracts.BoundModelSelection, error) {
	root, err := a.snapshotRoot()
	if err != nil {
		return nil, err
	}
	entry, err := exerciseModelEntry(root, call.ModelKey)
	if err != nil {
		return nil, err
	}
	return a.bindScenarioModel(call, entry)
}
