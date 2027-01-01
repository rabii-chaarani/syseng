package broker_test

import (
	"context"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func saveWorkspacePlan(t *testing.T, h *broker.PlanningHost, d broker.WorkspaceDelivery, design *planningFixture, rules []bc.ConfiguredPlanningRule) (string, error) {
	ctx := t.Context()
	var id string
	configureWorkspaceRules(t, h, d, rules)
	received := make(chan api.PlanningReply, 1)
	publish := func(_ context.Context, r api.PlanningReply) error {
		if r.ReturnedPlan == nil || len(r.ReturnedPlan.Tasks) != 1 {
			t.Fatalf("plan %+v", r)
		}
		id = r.RequestId
		received <- r
		return nil
	}

	if h.PlanWorkspace(ctx, d, publish, received) == nil || id != "" {
		t.Fatal("planned before validation")
	}
	if _, err := design.final.Review(ctx); err != nil {
		return "", err
	}
	err := h.PlanWorkspace(ctx, d, publish, received)
	return id, err
}

func configureWorkspaceRules(t *testing.T, h *broker.PlanningHost, d broker.WorkspaceDelivery, rules []bc.ConfiguredPlanningRule) {
	ctx := t.Context()
	req := make(chan api.EngineerCall, 1)
	rep := make(chan api.WorkflowReply, 1)
	req <- bc.ConfigurePlanningRules{Rules: rules}

	if err := h.Engineer(ctx, api.EngineerWorkflowPort{Request: req, Reply: rep}, d.Engineer, make(chan api.PlanningReply)); err != nil {
		t.Fatal(err)
	}
	if (<-rep).(api.PlanningRuleReply).Outcome != "configured" {
		t.Fatal("rules")
	}
}
