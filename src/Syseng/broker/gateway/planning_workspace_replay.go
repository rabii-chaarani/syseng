package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (g *OperationGateway) recheckPlan(ctx context.Context, proof bc.PlanningAdmissionProof, start api.StartPlanning, snapshot *bc.ProjectRecordsResult) (*bc.ImplementationPlan, error) {
	if start.ModelRevision == "" || len(start.ScenarioSelections) == 0 {
		return nil, errWorkspacePlan
	}
	original := snapshot.PlanningSaveRead.CurrentCheckpoint.Original
	inputs := planning.AcceptedInput{Pin: *original.PinnedRevisionKey}
	result, err := inputs.Evaluate(ctx, proof, start, nil, planning.InputReaders{Revision: g.PlanningRevision, Configuration: g.readPlanningRules, Resolution: g.PlanningRules})
	if err != nil {
		return nil, err
	}
	if result.Record == nil || result.Record.Plan == nil {
		return nil, errWorkspacePlan
	}
	candidate := *result.Record
	candidate.Closed = true
	identity, err := bc.PlanningSavePayloadIdentity(proof.Caller, original.PinnedRevisionKey, candidate)
	if err != nil || identity != original.PayloadId {
		return nil, errWorkspacePlan
	}
	return snapshot.Planning.Plan, nil
}
