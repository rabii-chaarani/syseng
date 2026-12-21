package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// dispatchModelOperation runs only after the common model evidence checks.
func (a *Adapter) dispatchModelOperation(ctx context.Context, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	switch call.Operation {
	case contracts.ModelEvidenceOperationInspectDesignReview:
		return a.inspectDesignReview(ctx, call)
	case contracts.ModelEvidenceOperationInspectStructure:
		return a.inspectStructure(ctx, call)
	case contracts.ModelEvidenceOperationInspectFeatures:
		return a.inspectFeatures(ctx, call)
	case contracts.ModelEvidenceOperationLoad:
		return a.load(ctx, call)
	case contracts.ModelEvidenceOperationValidate:
		return a.validate(ctx, call)
	case contracts.ModelEvidenceOperationPrepareExercise:
		return a.prepareExercise(ctx, call)
	case contracts.ModelEvidenceOperationExercise:
		return a.exercise(ctx, call)
	case contracts.ModelEvidenceOperationLaunchEarlySimulation:
		return a.launchEarlySimulation(ctx, call)
	case contracts.ModelEvidenceOperationObserveEarlySimulation:
		return a.observeEarlySimulation(ctx, call)
	case contracts.ModelEvidenceOperationResolveTraceAction:
		return a.resolveTraceAction(ctx, call)
	case contracts.ModelEvidenceOperationVerifyTraceActions:
		return a.verifyTraceActions(ctx, call)
	case contracts.ModelEvidenceOperationInspectSourceGeneration:
		return a.inspectSourceGeneration(ctx, call)
	default:
		return blocked(call.Scope, "unsupported model evidence operation")
	}
}
