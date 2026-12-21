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
	var staged *planningSaveOperation
	reply, err := g.planWithInputs(ctx, proof, start, nil, &staged)
	return g.planningDelivery(reply, staged, err)
}

func (g *OperationGateway) planWithInputs(ctx context.Context, proof bc.PlanningAdmissionProof, call api.WorkflowCall, record *bc.RequestEvidence, staged **planningSaveOperation) (api.PlanningReply, error) {
	var zero api.PlanningReply
	id, caller := proof.RequestIdentity, proof.Caller
	key := planningReplyKey{caller: caller, request: id}
	accepted := g.planningInputs[key]
	result, err := accepted.Evaluate(ctx, proof, call, record, planning.InputReaders{Revision: g.PlanningRevision, Configuration: g.readPlanningRules, Resolution: g.PlanningRules})
	if err != nil {
		return zero, err
	}
	if result.RequestId != id || result.Recipient != caller.PrincipalId || result.ReturnedPlan != nil {
		return zero, errors.New("unbound planning response")
	}
	reply := api.PlanningReply{RequestId: id, Outcome: result.Outcome, Details: result.Details}
	if result.Outcome == "refused" {
		return reply, nil
	}
	if result.Record == nil || result.Record.RequestId != id || result.Record.CallerId != caller.PrincipalId {
		return zero, errors.New("unbound planning record")
	}
	accepted.Pending = result.Pending
	accepted.Identity, err = bc.PlanningRecordIdentity(caller, &accepted.Pin, *result.Record)
	if err != nil {
		return zero, err
	}
	update := &bc.ProjectRecordUpdate{Caller: caller, Planning: result.Record}
	var receipt *bc.StoreReceipt
	if write, ok := ctx.Value(planningWriterKey{}).(planningWriter); ok {
		receipt, err = write(ctx, update, &accepted.Pin)
	} else if g.PlanningInputs != nil {
		receipt, err = g.PlanningInputs.CommitPlanningInput(ctx, update, accepted.Pin)
	} else {
		return zero, errors.New("planning input store unavailable")
	}
	if err != nil {
		return zero, err
	}
	if receipt == nil || !receipt.Committed || receipt.Blocker != nil {
		return zero, errors.New("planning record not accepted")
	}
	if g.planningInputs == nil {
		g.planningInputs = make(map[planningReplyKey]planning.AcceptedInput)
	}
	if result.Record.Closed {
		delete(g.planningInputs, key)
	} else {
		g.planningInputs[key] = accepted
	}
	if result.Record.Plan != nil {
		return g.continueRetainedPlanning(ctx, caller, api.ContinuePlanning{RequestId: id}, staged)
	}
	return reply, nil
}
