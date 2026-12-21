package gateway

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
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
	reply, err := g.planWithInputs(ctx, proof, start, current, &staged)
	return g.planningDelivery(reply, staged, err)
}

func (g *OperationGateway) planWithInputs(ctx context.Context, proof bc.PlanningAdmissionProof, call api.WorkflowCall, current *bc.ProjectRecordsResult, staged **planningSaveOperation) (api.PlanningReply, error) {
	var zero api.PlanningReply
	if g.PlanningOwner == nil {
		return zero, errors.New("planning owner unavailable")
	}
	proof.Exchange.RequestId = "planning-input"
	dispatch := bc.WorkflowDispatch{InvocationId: proof.Exchange.InvocationId, Caller: proof.Caller, Request: call}
	binding := &planning.InputBinding{Context: ctx, Proof: proof, Current: current, Revision: g.PlanningRevision, Resolution: g.PlanningRules}
	g.PlanningOwner.Binding = binding
	if err := g.sendReceiptBoundPlanningDispatch(ctx, dispatch, &proof); err != nil {
		return zero, err
	}
	var candidate bool
	for {
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case selection, ok := <-g.Plans.RecordSelection:
			if !ok {
				return zero, errors.New("closed planning input selection")
			}
			g.planningOwnerResponse = planningOwnerNeedsRecords
			if selection == nil || selection.Caller != proof.Caller || selection.PlanningRead == nil || selection.PlanningRead.PlanningRequestId != proof.RequestIdentity || selection.PlanningRead.Exchange.InvocationId != dispatch.InvocationId || selection.PlanningRead.Kind != bc.PlanningInputReadKindConfiguredRules {
				return zero, errors.New("wrong planning configuration read")
			}
			records, err := g.readPlanningRules(ctx, *selection.PlanningRead)
			if err != nil {
				return zero, err
			}
			if err := g.sendPlanningRecordsResponse(ctx, records); err != nil {
				return zero, err
			}
		case update, ok := <-g.Plans.RecordUpdate:
			if !ok {
				return zero, errors.New("closed planning input update")
			}
			g.planningOwnerResponse = planningOwnerNeedsReceipt
			if update == nil || update.Caller != proof.Caller || update.Planning == nil || update.Planning.RequestId != proof.RequestIdentity || update.Planning.CallerId != proof.Caller.PrincipalId {
				return zero, errors.New("unbound planning input update")
			}
			receipt, err := g.commitPlanningInput(ctx, &bc.ProjectRecordUpdate{Caller: proof.Caller, Planning: update.Planning}, binding.Pin)
			if err != nil {
				return zero, err
			}
			candidate = update.Planning.Plan != nil
			// Once Records has committed, the owner must accept that fact even
			// if the invocation ends before the reply can be delivered.
			ackCtx := ctx
			if receipt != nil && receipt.Committed && receipt.Blocker == nil && g.PlanningLifetime != nil {
				ackCtx = g.PlanningLifetime
			}
			if err := g.sendPlanningCommitResponse(ackCtx, receipt); err != nil {
				return zero, err
			}
		case result, ok := <-g.Plans.Staged:
			reply, err := g.checkPlanningReply(ctx, proof.RequestIdentity, result, ok)
			if err != nil || !candidate {
				return reply, err
			}
			return g.continueRetainedPlanning(ctx, proof.Caller, api.ContinuePlanning{RequestId: proof.RequestIdentity}, staged)
		}
	}
}

func (g *OperationGateway) commitPlanningInput(ctx context.Context, update *bc.ProjectRecordUpdate, pin string) (*bc.StoreReceipt, error) {
	if write, ok := ctx.Value(planningWriterKey{}).(planningWriter); ok {
		return write(ctx, update, &pin)
	}
	if g.PlanningInputs == nil {
		return nil, errors.New("planning input store unavailable")
	}
	return g.PlanningInputs.CommitPlanningInput(ctx, update, pin)
}
