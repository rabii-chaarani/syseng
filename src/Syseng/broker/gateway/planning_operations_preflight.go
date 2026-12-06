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
	for gateway.planningPending {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case _, ok := <-gateway.Plans.RecordSelection:
			if !ok {
				return errors.New("planning record selection port is closed")
			}
			if err := sendPlanningValue(ctx, gateway.Plans.ProjectRecords, (*brokercontracts.ProjectRecordsResult)(nil)); err != nil {
				return err
			}
		case _, ok := <-gateway.Plans.RecordUpdate:
			if !ok {
				return errors.New("planning record update port is closed")
			}
			if err := sendPlanningValue(ctx, gateway.Plans.CommitReceipt, (*brokercontracts.StoreReceipt)(nil)); err != nil {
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
