package gateway

import (
	"context"
	"crypto/rand"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"strings"
)

func (g *OperationGateway) StartPlanningForDelivery(ctx context.Context, caller api.AuthenticatedCaller, start api.StartPlanning) (api.PlanningReply, func(context.Context, api.PlanningReply) error, error) {
	var zero api.PlanningReply
	if !bc.PlanningAdmissionEnabled() || g == nil || !g.SolePlanningOwner || g.PlanningRevision == nil || strings.TrimSpace(start.ModelRevision) == "" || len(start.ScenarioSelections) == 0 {
		return zero, nil, errors.New("planning start requires enabled owner, revision and selections")
	}
	id := rand.Text()
	if err := validatePlanningContinuation(ctx, g, caller, api.ContinuePlanning{RequestId: id}); err != nil {
		return zero, nil, err
	}
	if err := g.acquireAdmission(ctx); err != nil {
		return zero, nil, err
	}
	defer g.releaseAdmission()
	if err := g.discardPendingPlanningReply(ctx); err != nil {
		return zero, nil, err
	}
	proof := bc.PlanningAdmissionProof{Caller: caller, Exchange: bc.EvidenceExchange{InvocationId: rand.Text(), RequestId: "admission"}, RequestIdentity: id, OwnerIdentity: id}
	current, err := g.readPlanningRequest(ctx, caller, id, proof.Exchange.InvocationId, "preflight-record")
	if err != nil {
		return zero, nil, err
	}
	if current.Planning != nil || current.PlanningSaveRead != nil {
		return zero, nil, errors.New("planning ID already in use")
	}
	result, err := planning.AdmitStart(ctx, proof, start, g.PlanningRevision)
	if err != nil {
		return zero, nil, err
	}
	if result.RequestId != id || result.Recipient != caller.PrincipalId || result.Record == nil || result.ReturnedPlan != nil {
		return zero, nil, errors.New("unbound planning response")
	}
	receipt, err := g.writePlanningRecords(ctx, &bc.ProjectRecordUpdate{Caller: caller, Planning: result.Record})
	if err != nil {
		return zero, nil, err
	}
	if receipt == nil || !receipt.Committed || receipt.Blocker != nil {
		return zero, nil, errors.New("planning record not accepted")
	}
	return api.PlanningReply{RequestId: id, Outcome: result.Outcome, Details: result.Details}, nil, nil
}
