package gateway

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (gateway *OperationGateway) readRecords(ctx context.Context, selection *brokercontracts.RecordSelection) (*brokercontracts.ProjectRecordsResult, bool, error) {
	if gateway.Records.Selection == nil || gateway.Records.Records == nil {
		return nil, false, nil
	}
	if gateway.planningCommitPending {
		if _, err := gateway.receivePlanningCommit(ctx); err != nil {
			return nil, false, err
		}
	}
	if gateway.recordsPending {
		open, err := gateway.discardPendingRecordRead(ctx)
		if err != nil {
			return nil, false, err
		}
		if !open {
			return nil, false, nil
		}
	}
	sent, err := sendRecordSelection(ctx, gateway.Records.Selection, selection)
	if err != nil || !sent {
		return nil, false, err
	}
	gateway.recordsPending = true
	return gateway.receiveRecordResult(ctx)
}
