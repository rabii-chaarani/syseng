package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (gateway *OperationGateway) readPlanningRequest(ctx context.Context, caller contracts.AuthenticatedCaller, id, invocation, exchange string) (*brokercontracts.ProjectRecordsResult, error) {
	key := brokercontracts.PlanningInputReadKey{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: invocation, RequestId: exchange},
		Caller:   caller, PlanningRequestId: id, Kind: brokercontracts.PlanningInputReadKindDurableAcceptedRequest,
	}
	result, open, err := gateway.readRecords(ctx, &brokercontracts.RecordSelection{Caller: caller, PlanningRead: &key})
	if err != nil {
		return nil, err
	}
	if !open || result == nil || result.Blocker != nil || result.PlanningRead == nil || result.PlanningRead.Read != key {
		return nil, errors.New("planning continuation has no independently scoped durable read")
	}
	receipt := result.PlanningRead
	if result.Planning == nil && receipt.Status == brokercontracts.PlanningInputReadStatusVerifiedAbsent {
		return result, nil
	}
	if result.Planning != nil && result.Planning.RequestId == id && result.Planning.CallerId == caller.PrincipalId &&
		receipt.Status == brokercontracts.PlanningInputReadStatusObserved {
		identity, err := brokercontracts.PlanningRecordIdentity(caller, receipt.EstablishedPin, *result.Planning)
		if err == nil && receipt.PayloadIdentity != nil && *receipt.PayloadIdentity == identity {
			// A newly staged candidate has independent live pin evidence. Join it
			// only to the exact open record read from Records, before the first fence.
			if result.Planning.Plan != nil && !result.Planning.Closed && result.PlanningSaveRead == nil && receipt.EstablishedPin == nil {
				accepted, live := gateway.planningInputs[planningReplyKey{caller: caller, request: id}]
				if live {
					if accepted.Identity != identity || receipt.AcceptedStateIdentity == nil || *receipt.AcceptedStateIdentity != identity {
						return nil, errors.New("staged candidate changed")
					}
					bound, err := brokercontracts.PlanningSavePayloadIdentity(caller, &accepted.Pin, *result.Planning)
					if err != nil {
						return nil, err
					}
					receipt.EstablishedPin = &accepted.Pin
					receipt.PayloadIdentity = &bound
					receipt.AcceptedStateIdentity = &bound
				}
			}
			return result, nil
		}
	}
	return nil, errors.New("planning continuation evidence is unavailable")
}
