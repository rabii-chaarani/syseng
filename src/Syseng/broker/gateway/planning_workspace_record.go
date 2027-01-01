package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (g *OperationGateway) deliveredPlan(ctx context.Context, proof bc.PlanningAdmissionProof) (*bc.ProjectRecordsResult, error) {
	caller, id := proof.Caller, proof.RequestIdentity
	current, err := g.readPlanningRequest(ctx, caller, id, proof.Exchange.InvocationId, "workspace")
	if err != nil {
		return nil, err
	}
	if current.PlanningSaveRead == nil || current.PlanningSaveRead.CurrentCheckpoint == nil {
		return nil, errWorkspacePlan
	}
	original := current.PlanningSaveRead.CurrentCheckpoint.Original
	if original.Caller != caller || original.PlanningRequestId != id || original.PinnedRevisionKey == nil || *original.PinnedRevisionKey == "" {
		return nil, errWorkspacePlan
	}
	return g.publishedPlan(ctx, original)
}
