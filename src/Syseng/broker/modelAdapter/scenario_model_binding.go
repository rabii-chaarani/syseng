package modeladapter

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) bindScenarioModel(call *contracts.ScenarioModelResolutionCall, entry string) (*contracts.BoundModelSelection, error) {
	state := a.scenarioState()
	if previous, ok := state.selection(call.Exchange.InvocationId); ok {
		if !sameResolvedScenarioModel(previous, call, entry, a.Scope) {
			return nil, errors.New("exercise model selection does not match the invocation's established exchange")
		}
		return &contracts.BoundModelSelection{Scope: previous.scope, ModelEntry: previous.modelEntry}, nil
	}
	selection := resolvedScenarioModel{exchange: call.Exchange, caller: call.Caller, scope: a.Scope, modelKey: call.ModelKey, modelEntry: entry}
	previous, exists := state.storeSelection(call.Exchange.InvocationId, selection)
	if exists {
		if !sameResolvedScenarioModel(previous, call, entry, a.Scope) {
			return nil, errors.New("exercise model selection does not match the invocation's established exchange")
		}
		return &contracts.BoundModelSelection{Scope: previous.scope, ModelEntry: previous.modelEntry}, nil
	}
	return &contracts.BoundModelSelection{Scope: a.Scope, ModelEntry: entry}, nil
}
