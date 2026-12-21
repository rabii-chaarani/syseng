package gateway

import (
	"context"
	"errors"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (g *OperationGateway) ConfigurePlanningRules(ctx context.Context, c api.AuthenticatedCaller, config bc.ConfigurePlanningRules) (api.PlanningRuleReply, error) {
	var zero api.PlanningRuleReply
	if ctx == nil || g == nil || !bc.PlanningAdmissionEnabled() || c.Role != api.CallerRoleEngineer || strings.TrimSpace(c.PrincipalId) == "" || strings.TrimSpace(c.ProjectId) == "" {
		return zero, errors.New("planning configuration requires authenticated engineer")
	}
	if err := g.acquireAdmission(ctx); err != nil {
		return zero, err
	}
	defer g.releaseAdmission()
	if err := g.discardPendingPlanningReply(ctx); err != nil {
		return zero, err
	}
	receipt, err := g.writePlanningRecords(ctx, &bc.ProjectRecordUpdate{Caller: c, PlanningRules: &config})
	if err != nil {
		return zero, err
	}
	if receipt == nil {
		return zero, errors.New("missing configuration receipt")
	}
	if !receipt.Committed || receipt.Blocker != nil {
		return api.PlanningRuleReply{Outcome: "blocked", Blocker: receipt.Blocker}, nil
	}
	return api.PlanningRuleReply{Outcome: "configured"}, nil
}

func (g *OperationGateway) readPlanningRules(ctx context.Context, key bc.PlanningInputReadKey) (*bc.ProjectRecordsResult, error) {
	result, open, err := g.readRecords(ctx, &bc.RecordSelection{Caller: key.Caller, PlanningRead: &key})
	if err != nil {
		return nil, err
	}
	if !open || result == nil || result.Blocker != nil {
		return nil, errors.New("planning configuration unavailable")
	}
	return result, nil
}
