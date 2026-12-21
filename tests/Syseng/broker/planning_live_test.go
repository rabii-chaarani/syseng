package broker_test

import (
	"context"
	"fmt"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"path/filepath"
	"slices"
	"testing"
)

func livePlanning(t *testing.T, run func(context.Context, *gateway.OperationGateway, api.AuthenticatedCaller) error) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	err := broker.WithGovernedRecords(t.Context(), filepath.Join(t.TempDir(), "plan.sqlite"), func(ctx context.Context, g *gateway.OperationGateway) error {
		return run(ctx, g, api.AuthenticatedCaller{ProjectId: "A", PrincipalId: "one", Role: api.CallerRoleEngineer})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLivePlanningAdmission(t *testing.T) {
	livePlanning(t, func(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller) error {
		g.PlanningRevision = func(_ context.Context, k bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
			if k.Kind != bc.PlanningInputReadKindRequestedRevision || k.RevisionKey == nil || *k.RevisionKey != "missing" || k.Exchange.InvocationId == "" || k.PlanningRequestId == "" {
				return nil, bc.PlanningInputReadReceipt{}, fmt.Errorf("unscoped revision query %+v", k)
			}
			return nil, bc.PlanningInputReadReceipt{Read: k, Status: bc.PlanningInputReadStatusVerifiedAbsent}, nil
		}
		start := api.StartPlanning{ModelRevision: "missing", ScenarioSelections: []string{"Review"}}
		ids := map[string]bool{}
		for _, role := range []api.CallerRole{api.CallerRoleEngineer, api.CallerRoleEngineer, api.CallerRoleAgent} {
			c.Role = role
			reply, _, err := g.StartPlanningForDelivery(ctx, c, start)
			if err != nil || reply.RequestId == "" || ids[reply.RequestId] || reply.Outcome != "unavailableRevision" || reply.ReturnedPlan != nil || !slices.Equal(reply.Details, []string{"missing"}) {
				return fmt.Errorf("fresh request %+v, %v", reply, err)
			}
			ids[reply.RequestId] = true
			for _, who := range []api.AuthenticatedCaller{c, {Role: role, PrincipalId: "two", ProjectId: "A"}, {Role: role, PrincipalId: "one", ProjectId: "B"}} {
				retry, err := g.ContinuePlanning(ctx, who, api.ContinuePlanning{RequestId: reply.RequestId})
				if err != nil || retry.RequestId != reply.RequestId || retry.Outcome != "refused" || retry.ReturnedPlan != nil {
					return fmt.Errorf("closed or foreign %+v, %v", retry, err)
				}
			}
		}
		t.Setenv("SYSENG_ENABLE_PLAN_START", "0")
		if _, _, err := g.StartPlanningForDelivery(ctx, c, start); err == nil {
			return fmt.Errorf("disabled start accepted")
		}
		return nil
	})
}
