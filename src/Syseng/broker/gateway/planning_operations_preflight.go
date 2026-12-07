package gateway

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (gateway *OperationGateway) discardPendingPlanningReply(ctx context.Context) error {
	if !gateway.planningPending {
		return nil
	}
	if gateway.planningReceiptFlow {
		return gateway.discardPendingGovernedPlanningReply(ctx)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case _, ok := <-gateway.Plans.Staged:
		gateway.planningPending = false
		if !ok {
			return errors.New("planning workflow reply channel is closed")
		}
		return nil
	}
}

// A timed-out caller cannot authorize another provider action. Unblock only
// the outstanding owner, allowing its durable fence to drive later recovery.
func (gateway *OperationGateway) discardPendingGovernedPlanningReply(ctx context.Context) error {
	if gateway.planningAdmissionPending {
		if err := sendPlanningValue(ctx, gateway.Plans.PlanningAdmission, (*brokercontracts.PlanningAdmissionProof)(nil)); err != nil {
			return err
		}
		gateway.planningAdmissionPending = false
	}
	if err := gateway.denyPendingPlanningOwnerResponse(ctx); err != nil {
		return err
	}
	for gateway.planningPending {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case _, ok := <-gateway.Plans.RecordSelection:
			if !ok {
				return errors.New("planning record selection port is closed")
			}
			gateway.planningOwnerResponse = planningOwnerNeedsRecords
			if err := gateway.sendPlanningRecordsResponse(ctx, nil); err != nil {
				return err
			}
		case _, ok := <-gateway.Plans.RecordUpdate:
			if !ok {
				return errors.New("planning record update port is closed")
			}
			gateway.planningOwnerResponse = planningOwnerNeedsReceipt
			if err := gateway.sendPlanningCommitResponse(ctx, nil); err != nil {
				return err
			}
		case _, ok := <-gateway.Plans.Staged:
			gateway.planningPending = false
			gateway.planningReceiptFlow = false
			if !ok {
				return errors.New("planning workflow reply channel is closed")
			}
		}
	}
	return nil
}

type planningOwnerResponse uint8

const (
	planningOwnerResponseIdle planningOwnerResponse = iota
	planningOwnerNeedsRecords
	planningOwnerNeedsReceipt
)

func (gateway *OperationGateway) denyPendingPlanningOwnerResponse(ctx context.Context) error {
	switch gateway.planningOwnerResponse {
	case planningOwnerNeedsRecords:
		return gateway.sendPlanningRecordsResponse(ctx, nil)
	case planningOwnerNeedsReceipt:
		return gateway.sendPlanningCommitResponse(ctx, nil)
	default:
		return nil
	}
}

func (gateway *OperationGateway) sendPlanningRecordsResponse(ctx context.Context, result *brokercontracts.ProjectRecordsResult) error {
	if err := sendPlanningValue(ctx, gateway.Plans.ProjectRecords, result); err != nil {
		return err
	}
	gateway.planningOwnerResponse = planningOwnerResponseIdle
	return nil
}

func (gateway *OperationGateway) sendPlanningCommitResponse(ctx context.Context, receipt *brokercontracts.StoreReceipt) error {
	if err := sendPlanningValue(ctx, gateway.Plans.CommitReceipt, receipt); err != nil {
		return err
	}
	gateway.planningOwnerResponse = planningOwnerResponseIdle
	return nil
}
