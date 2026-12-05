package modeladapter

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) preparationSelection(call contracts.ModelEvidenceCall) (resolvedScenarioModel, error) {
	if reason := validatePreparationEnvelope(call, a.Scope); reason != "" {
		return resolvedScenarioModel{}, errors.New(reason)
	}
	selection, ok := a.scenarioState().selection(call.Exchange.InvocationId)
	if !ok {
		return resolvedScenarioModel{}, errors.New("scenario model selection has not been resolved for this invocation")
	}
	if selection.exchange.RequestId == call.Exchange.RequestId {
		return resolvedScenarioModel{}, errors.New("scenario preparation exchange must differ from the model selection exchange")
	}
	if selection.exchange.InvocationId != call.Exchange.InvocationId || selection.scope != call.Scope || selection.modelEntry != call.ModelEntry || selection.modelKey != call.Scenario.ModelKey {
		return resolvedScenarioModel{}, errors.New("scenario preparation does not match the authenticated model selection")
	}
	return selection, nil
}
