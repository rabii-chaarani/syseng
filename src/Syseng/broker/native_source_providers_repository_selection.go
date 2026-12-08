package broker

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (service nativeSourceRepositoryProvider) resolveSelection(ctx context.Context, invocationID string,
	caller contracts.AuthenticatedCaller, snapshotKey string,
) (brokercontracts.EvidenceScope, error) {
	var empty brokercontracts.EvidenceScope
	exchange, err := nativeSourceEvidenceExchange(invocationID)
	if err != nil {
		return empty, err
	}
	request := &brokercontracts.RepositorySelectionResolutionCall{Exchange: exchange, Caller: caller, SnapshotKey: snapshotKey}
	select {
	case <-ctx.Done():
		return empty, ctx.Err()
	case service.selectionRequests <- request:
	}
	select {
	case <-ctx.Done():
		return empty, ctx.Err()
	case result := <-service.selectionResults:
		return checkedRepositoryScope(result, exchange, caller)
	}
}
