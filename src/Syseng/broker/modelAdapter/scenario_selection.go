package modeladapter

import (
	"context"
	"errors"
	"io/fs"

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
	root, err := a.snapshotRoot()
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	entry, err := exerciseModelEntry(root, call.ModelKey)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
		result.ReadFailure = &contracts.ModelSelectionReadFailure{Scope: a.Scope, Reason: err.Error()}
		return result
	}
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	bound, err := a.bindScenarioModel(call, entry)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	result.Bound = bound
	return result
}
