package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a Adapter) inspectStructure(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	if err := validateStructureRequest(ctx, call); err != nil {
		return blocked(call.Scope, err.Error())
	}
	root, entry, err := canonicalStructureEntry(a, call.ModelEntry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	export, err := a.openModelAPI(ctx, root, entry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	model, err := export.projectSubmittedStructure()
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if ctx.Err() != nil {
		return blocked(call.Scope, "component structure inspection was canceled")
	}
	return contracts.ModelEvidenceResult{Scope: call.Scope, SubmittedModel: &model}
}
