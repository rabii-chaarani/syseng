package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) contractSetupReceipt(ctx context.Context, call contracts.ModelEvidenceCall, root, entry string) (*contracts.SourceGenerationReceipt, *contracts.ModelEvidenceResult) {
	sources, export, refusal := a.contractSetupModelExport(ctx, call, root, entry)
	if refusal != nil {
		return nil, refusal
	}
	model, err := newScenarioAPIModel(export)
	if err != nil {
		return nil, contractSetupBlocker(call.Scope, err)
	}
	projector, err := newSourceGenerationProjector(root, sources, model)
	if err != nil {
		return nil, contractSetupBlocker(call.Scope, err)
	}
	receipt := contracts.SourceGenerationReceipt{
		Selection: contracts.BoundModelSelection{Scope: call.Scope, ModelEntry: entry},
		Units:     projector.reachedUnits(projector.entryDefinitions(entry)),
	}
	restrictToDeclarationOnlyScope(projector, model, &receipt)
	return &receipt, nil
}
