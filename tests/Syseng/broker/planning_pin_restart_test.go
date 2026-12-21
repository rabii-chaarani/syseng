package broker_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestLivePlanningRetainedPinBeforeFence(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	recordPath := filepath.Join(t.TempDir(), "records.sqlite")
	engineer := api.AuthenticatedCaller{ProjectId: "p", PrincipalId: "e", Role: api.CallerRoleEngineer}
	var id string
	err := broker.WithGovernedRecords(t.Context(), recordPath, func(ctx context.Context, g *gateway.OperationGateway) error {
		setRevision(g, denseRevision())
		open, _, err := g.StartPlanningForDelivery(ctx, engineer, api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task03"}})
		if err != nil || open.Outcome != "configureRules" || open.RequestId == "" {
			return fmt.Errorf("initial reply %+v: %v", open, err)
		}
		id = open.RequestId
		if err := configureCandidate(ctx, g, engineer); err != nil {
			return err
		}
		disconnected := make(chan bc.WorkflowDispatch)
		original := g.Plans.Dispatch
		// Disconnect the next dispatch after admitting the input correction.
		go func() {
			select {
			case d := <-disconnected:
				close(disconnected)
				original <- d
			case <-ctx.Done():
			}
		}()
		g.Plans.Dispatch = disconnected
		if _, _, err = g.ContinuePlanningForDelivery(ctx, engineer, api.ContinuePlanning{RequestId: id}); err == nil {
			return fmt.Errorf("save ran after dispatch channel closed")
		}
		g.Records.Selection <- &bc.RecordSelection{Caller: engineer, RequestId: &id}
		found := <-g.Records.Records
		if found == nil || found.Planning == nil || found.Planning.Closed || found.Planning.Plan == nil || found.PlanningSaveRead != nil {
			return fmt.Errorf("no open staged candidate without save checkpoint: %+v", found)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = broker.WithGovernedRecords(t.Context(), recordPath, func(ctx context.Context, g *gateway.OperationGateway) error {
		saved, _, err := g.ContinuePlanningForDelivery(ctx, engineer, api.ContinuePlanning{RequestId: id})
		if err != nil || saved.ReturnedPlan == nil {
			return fmt.Errorf("restart reply %+v: %v", saved, err)
		}
		store, err := readPlanningRecoveryFixture(ctx, g, engineer, id)
		if err != nil {
			return err
		}
		pin := store.PlanningSaveRead.CurrentCheckpoint.Original.PinnedRevisionKey
		if pin == nil || *pin != "immutable" {
			return fmt.Errorf("restart saved original ID with no original pin: %v", pin)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
