package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (g *OperationGateway) publishedPlan(ctx context.Context, original bc.PlanningSaveExchange) (*bc.ProjectRecordsResult, error) {
	snapshot, err := g.readOriginalPlanningEffect(ctx, original)
	if err != nil {
		return nil, err
	}
	saved := snapshot.PlanningSaveRead
	if _, err := bc.VerifiedPlanningPublication(original, saved.OriginalReceipt, snapshot.Planning, saved.RetainedPublication); err != nil {
		return nil, err
	}
	if saved.OwnerApplication == nil || !validRecoveredPlanningApplication(saved, saved.CurrentCheckpoint.CheckpointIdentity, bc.PlanningStoreDispositionCommitted, snapshot.Planning) {
		return nil, errWorkspacePlan
	}
	return snapshot, nil
}
