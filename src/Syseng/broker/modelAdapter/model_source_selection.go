package modeladapter

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
)

func (a Adapter) completeModelSelection(ctx context.Context, call contracts.ModelSelectionResolutionCall, root, entry string,
	result *contracts.ModelSelectionResolutionResult) *contracts.ModelSelectionResolutionResult {
	if call.Operation == contracts.ModelEvidenceOperationInspectSourceGeneration {
		if call.Caller.Role != contractbase.CallerRoleAgent || call.ModelEntry != entry {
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
