package broker_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestLivePlanningOwnerAdmission(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	path := filepath.Join(t.TempDir(), "records.sqlite")
	c := api.AuthenticatedCaller{PrincipalId: "one", ProjectId: "project", Role: api.CallerRoleEngineer}
	start := api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"typo"}}
	disconnected := make(chan bc.WorkflowDispatch)
	close(disconnected)
	var id string
	err := broker.WithGovernedRecords(t.Context(), path, func(ctx context.Context, g *gateway.OperationGateway) error {
		setRevision(g, denseRevision())
		original := g.Plans.Dispatch
		g.Plans.Dispatch = disconnected
		if reply, _, err := g.StartPlanningForDelivery(ctx, c, start); err == nil || reply.RequestId != "" {
			return fmt.Errorf("start bypassed owner %+v", reply)
		}
		g.Plans.Dispatch = original
		reply, _, err := g.StartPlanningForDelivery(ctx, c, start)
		if err != nil {
			return err
		}
		id = reply.RequestId
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = broker.WithGovernedRecords(t.Context(), path, func(ctx context.Context, g *gateway.OperationGateway) error {
		setRevision(g, denseRevision())
		retry := api.ContinuePlanning{RequestId: id, Corrections: []pc.ScenarioSelectionCorrection{{UnresolvedSelection: "typo", ReplacementSelection: "Task01"}}}
		original := g.Plans.Dispatch
		g.Plans.Dispatch = disconnected
		if reply, err := g.ContinuePlanning(ctx, c, retry); err == nil || reply.RequestId != "" {
			return fmt.Errorf("correction bypassed owner %+v", reply)
		}
		g.Plans.Dispatch = original
		reply, err := g.ContinuePlanning(ctx, c, retry)
		if err != nil || reply.Outcome != "configureRules" || reply.RequestId != id {
			return fmt.Errorf("restored correction %+v %v", reply, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
