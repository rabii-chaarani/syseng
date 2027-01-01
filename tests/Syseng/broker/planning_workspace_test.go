package broker_test

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestWorkspaceSavedPlan(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	livePlanning(t, func(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller) error {
		if err := configureCandidate(ctx, g, c); err != nil {
			return err
		}
		start := api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task03"}}
		reply, receive, err := g.StartPlanningForDelivery(ctx, c, start)
		if err != nil {
			return err
		}
		read := func(start api.StartPlanning, want bool) {
			t.Helper()
			plan, err := g.WorkspaceSavedPlan(ctx, c, reply.RequestId, start)
			if want && (err != nil || plan == nil || len(plan.Tasks) != 4) {
				t.Fatalf("saved plan %v %v", plan, err)
			}
			if !want && (err == nil || plan != nil) {
				t.Fatal("released unavailable or stale plan")
			}
		}
		read(start, false)
		if err := receive(ctx, reply); err != nil {
			return err
		}
		read(start, true)
		read(api.StartPlanning{ModelRevision: "stale", ScenarioSelections: start.ScenarioSelections}, false)
		read(api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task02"}}, false)
		t.Setenv("SYSENG_ENABLE_WORKSPACE", "0")
		read(start, false)
		t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
		if _, err := g.ConfigurePlanningRules(ctx, c, bc.ConfigurePlanningRules{}); err != nil {
			return err
		}
		read(start, false)
		return nil
	})
}
