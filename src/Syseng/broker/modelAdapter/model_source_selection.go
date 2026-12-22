package modeladapter

import (
	"context"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
)

func (a Adapter) completeModelSelection(ctx context.Context, call contracts.ModelSelectionResolutionCall, root, entry string,
	result *contracts.ModelSelectionResolutionResult) *contracts.ModelSelectionResolutionResult {
	review := call.Operation == contracts.ModelEvidenceOperationInspectDesignReview
	if review && (os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" || call.Caller.Role != contractbase.CallerRoleEngineer || call.ModelEntry != entry) {
		result.Blocker = stringPointer("design review requires enabled engineer access to the canonical entry")
		return result
	}
	if review || call.Operation == contracts.ModelEvidenceOperationInspectSourceGeneration {
		if !review && (call.Caller.Role != contractbase.CallerRoleAgent || call.ModelEntry != entry) {
			result.Blocker = stringPointer("source generation selection requires an agent and the canonical entry")
			return result
		}
		failure, err := observeSourceSelectionRead(ctx, a.Scope, root, entry)
		if err != nil {
			result.Blocker = stringPointer(err.Error())
			return result
		}
		if failure != nil {
			result.ReadFailure = failure
			return result
		}
	}
	result.Bound = &contracts.BoundModelSelection{Scope: a.Scope, ModelEntry: entry}
	return result
}
