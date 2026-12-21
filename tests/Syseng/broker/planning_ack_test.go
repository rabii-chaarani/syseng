package broker_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type interruptInputReceipt struct {
	write     func(context.Context, *bc.ProjectRecordUpdate, string) (*bc.StoreReceipt, error)
	interrupt func()
}

func (i interruptInputReceipt) CommitPlanningInput(ctx context.Context, update *bc.ProjectRecordUpdate, pin string) (*bc.StoreReceipt, error) {
	result, err := i.write(ctx, update, pin)
	if err == nil && result != nil && result.Committed {
		i.interrupt()
	}
	return result, err
}

func TestLivePlanningInputCommitSurvivesCallerLoss(t *testing.T) {
	livePlanning(t, func(ctx context.Context, g *gateway.OperationGateway, caller api.AuthenticatedCaller) error {
		setRevision(g, denseRevision())
		open, _, err := g.StartPlanningForDelivery(ctx, caller, api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task00", "typo"}})
		if err != nil || open.Outcome != "unresolvedSelections" || open.RequestId == "" {
			return fmt.Errorf("initial call %+v: %v", open, err)
		}
		original := g.PlanningInputs
		attempted, cancel := context.WithCancel(ctx)
		defer cancel()
		g.PlanningInputs = interruptInputReceipt{write: original.CommitPlanningInput, interrupt: cancel}
		correction := api.ContinuePlanning{RequestId: open.RequestId, Corrections: []pc.ScenarioSelectionCorrection{{UnresolvedSelection: "typo", ReplacementSelection: "Task03"}}}
		if reply, err := g.ContinuePlanning(attempted, caller, correction); err == nil || reply.RequestId != "" || attempted.Err() == nil {
			return fmt.Errorf("lost caller before reply %+v: %v", reply, err)
		}
		g.PlanningInputs = original
		g.Records.Selection <- &bc.RecordSelection{Caller: caller, RequestId: &open.RequestId}
		durable := <-g.Records.Records
		if durable == nil || durable.Planning == nil || !slices.Equal(durable.Planning.ScenarioSelections, []string{"Task00", "Task03"}) {
			return fmt.Errorf("correction did not commit %+v", durable)
		}
		retry, err := g.ContinuePlanning(ctx, caller, api.ContinuePlanning{RequestId: open.RequestId})
		if err != nil || retry.RequestId != open.RequestId || retry.Outcome != "configureRules" {
			return fmt.Errorf("could not reconcile the committed correction %+v: %v", retry, err)
		}
		return nil
	})
}
