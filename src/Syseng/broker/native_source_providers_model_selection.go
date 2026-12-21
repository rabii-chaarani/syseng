package broker

import (
	"context"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (service nativeSourceModelProvider) resolveSourceSelection(ctx context.Context, invocationID string,
	caller contracts.AuthenticatedCaller, scope brokercontracts.EvidenceScope, entry string,
) (*brokercontracts.BoundModelSelection, *brokercontracts.SourceGenerationSelectionReadFailure, error) {
	return service.resolveSelection(ctx, invocationID, caller, scope, entry, brokercontracts.ModelEvidenceOperationInspectSourceGeneration)
}

func (service nativeSourceModelProvider) resolveSelection(ctx context.Context, invocationID string,
	caller contracts.AuthenticatedCaller, scope brokercontracts.EvidenceScope, entry string, operation brokercontracts.ModelEvidenceOperation,
) (*brokercontracts.BoundModelSelection, *brokercontracts.SourceGenerationSelectionReadFailure, error) {
	exchange, err := nativeSourceEvidenceExchange(invocationID)
	if err != nil {
		return nil, nil, err
	}
	request := &brokercontracts.ModelSelectionResolutionCall{
		Exchange: exchange, Caller: caller, SnapshotKey: scope.SnapshotId, ModelEntry: entry,
		Operation: operation,
	}
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case service.selectionRequests <- request:
	}
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case result := <-service.selectionResults:
		return validatedNativeModelSelection(result, exchange, scope, entry)
	}
}
