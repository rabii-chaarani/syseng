package gateway

import (
	"context"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (gateway *OperationGateway) discardPendingRecordRead(ctx context.Context) (bool, error) {
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case _, ok := <-gateway.Records.Records:
		gateway.recordsPending = false
		return ok, nil
	}
}

func (gateway *OperationGateway) receiveRecordResult(ctx context.Context) (*brokercontracts.ProjectRecordsResult, bool, error) {
	var result *brokercontracts.ProjectRecordsResult
	var ok bool
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	case result, ok = <-gateway.Records.Records:
		gateway.recordsPending = false
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	return result, ok, nil
}
