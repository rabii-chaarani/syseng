package modeladapter

import (
	"context"
	"errors"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) prepareBoundScenario(ctx context.Context, call contracts.ModelEvidenceCall, selection resolvedScenarioModel) contracts.ModelEvidenceResult {
	root, err := a.snapshotRoot()
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if err := validateBoundModelEntry(root, selection.modelEntry); err != nil {
		return blocked(call.Scope, err.Error())
	}
	if err := readBoundModelEntry(root, selection.modelEntry); err != nil {
		if errors.Is(err, os.ErrPermission) {
			refusal := scenarioRefusal(contracts.ScenarioPreparationOutcomeUnreadableModel, err.Error(), "")
			return a.storeScenarioRefusal(call, refusal)
		}
		return blocked(call.Scope, err.Error())
	}
	model, err := a.openScenarioModel(ctx, root, selection.modelEntry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	return a.applyScenarioPreflight(model, call, selection)
}
