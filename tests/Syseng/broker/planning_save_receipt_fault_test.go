package broker_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestGovernedPlanningFencesAnUnattributedCommit(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "unattributed-save", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"PublishPlan"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "PublishPlan"}}},
	}
	err := broker.WithGovernedRecords(ctx, filepath.Join(t.TempDir(), "records.sqlite"), func(ctx context.Context, edge *gateway.OperationGateway) error {
		select {
		case edge.Records.Update <- &brokercontracts.ProjectRecordUpdate{Caller: caller, Planning: &record}:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case receipt := <-edge.Records.Commit:
			if receipt == nil || !receipt.Committed {
				return errors.New("the fixture did not seed an open retained record")
			}
		case <-ctx.Done():
			return ctx.Err()
		}
		foreign := caller
		foreign.ProjectId = "other-project"
		request := contracts.ContinuePlanning{RequestId: record.RequestId}
		denied, err := edge.ContinuePlanning(ctx, foreign, request)
		if err != nil || denied.RequestId != request.RequestId || denied.Outcome != "refused" || denied.ReturnedPlan != nil {
			return fmt.Errorf("foreign project continuation = %+v, %v", denied, err)
		}
		select {
		case edge.Records.Selection <- &brokercontracts.RecordSelection{Caller: caller, RequestId: &record.RequestId}:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case unchanged := <-edge.Records.Records:
			if unchanged == nil || unchanged.Planning == nil || unchanged.Planning.Closed || unchanged.PlanningSaveRead != nil {
				return errors.New("foreign continuation opened a save fence or updated the original record")
			}
		case <-ctx.Done():
			return ctx.Err()
		}
		receipts := make(chan *brokercontracts.StoreReceipt)
		proxyCtx, stopProxy := context.WithCancel(ctx)
		defer stopProxy()
		go misattributeCommittedPlanningReceipt(proxyCtx, edge.Records.Commit, receipts)
		edge.Records.Commit = receipts

		reply, err := edge.ContinuePlanning(ctx, caller, request)
		if err == nil || reply.ReturnedPlan != nil {
			return fmt.Errorf("unattributed commit produced a plan: %+v, %v", reply, err)
		}
		committed, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
		if err != nil {
			return err
		}
		if !committed.Planning.Closed || committed.Planning.Plan == nil || len(committed.Planning.Plan.Tasks) != 1 ||
			committed.Planning.Plan.Tasks[0].SourceElement != "PublishPlan" {
			return fmt.Errorf("the authoritative record did not establish the original commit: %+v", committed.Planning)
		}
		original := committed.PlanningSaveRead.CurrentCheckpoint.Original.EffectId
		reply, err = edge.ContinuePlanning(ctx, caller, request)
		if err == nil || reply.ReturnedPlan != nil {
			return fmt.Errorf("the unresolved effect admitted a competing save or publication: %+v, %v", reply, err)
		}
		current, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
		if err != nil {
			return err
		}
		if current.PlanningSaveRead.CurrentCheckpoint.Original.EffectId != original {
			return errors.New("continuation replaced the unresolved original effect")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func misattributeCommittedPlanningReceipt(ctx context.Context, source <-chan *brokercontracts.StoreReceipt, output chan<- *brokercontracts.StoreReceipt) {
	defer close(output)
	for {
		select {
		case <-ctx.Done():
			return
		case receipt, ok := <-source:
			if !ok {
				return
			}
			if receipt != nil && receipt.Committed && receipt.PlanningResult != nil {
				altered, result := *receipt, *receipt.PlanningResult
				result.Saved.Exchange.RequestId = "unrelated-exchange"
				altered.PlanningResult = &result
				receipt = &altered
			}
			select {
			case output <- receipt:
			case <-ctx.Done():
				return
			}
		}
	}
}
