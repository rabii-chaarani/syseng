package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) requireUnknownPlanningRequest(ctx context.Context, caller contracts.AuthenticatedCaller, requestID string) error {
	selection := &brokercontracts.RecordSelection{Caller: caller, RequestId: &requestID}
	result, found, err := gateway.readRecords(ctx, selection)
	if err != nil {
		return err
	}
	if !found || result == nil || result.Blocker != nil || result.Planning != nil {
		return errors.New("planning continuation is unavailable")
	}
	return nil
}
