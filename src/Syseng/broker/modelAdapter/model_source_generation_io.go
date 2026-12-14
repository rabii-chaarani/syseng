package modeladapter

import (
	"context"
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) exportSourceGeneration(ctx context.Context, call contracts.ModelEvidenceCall, root, entry string) contracts.ModelEvidenceResult {
	sources, err := modelSources(root, entry)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	export, err := a.openModelAPIWithSources(ctx, root, sources)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	model, err := newScenarioAPIModel(export)
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	receipt, err := projectSourceGeneration(root, entry, sources, model, contracts.BoundModelSelection{
		Scope: call.Scope, ModelEntry: entry,
	})
	if err != nil {
		return blocked(call.Scope, err.Error())
	}
	if ctx.Err() != nil {
		return blocked(call.Scope, "model source generation was canceled")
	}
	return contracts.ModelEvidenceResult{Scope: call.Scope, SourceGeneration: &receipt}
}

func readSourceGenerationEntry(ctx context.Context, scope contracts.EvidenceScope, root, entry string) *contracts.ModelEvidenceResult {
	readErr := readBoundModelEntry(root, entry)
	if ctx.Err() != nil {
		result := blocked(scope, "model source generation was canceled")
		return &result
	}
	if readErr == nil {
		return nil
	}
	return &contracts.ModelEvidenceResult{
		Scope:                       scope,
		SourceGenerationReadFailure: confinedModelReadFailure(scope, readErr),
	}
}

func confinedModelReadFailure(scope contracts.EvidenceScope, readErr error) *contracts.ModelSelectionReadFailure {
	return &contracts.ModelSelectionReadFailure{
		Scope: scope, Reason: fmt.Sprintf("read confined model entry: %v", readErr),
	}
}
