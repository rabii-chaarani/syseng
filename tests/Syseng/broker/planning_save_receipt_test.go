package broker_test

import (
	"context"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestGovernedPlanningSaveReturnsExactDurablePlan(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	candidate := brokercontracts.ImplementationPlan{
		Tasks: []brokercontracts.ImplementationTask{
			{SourceElement: "CheckInputs"},
			{SourceElement: "PublishPlan", Prerequisites: []string{"CheckInputs"}},
		},
	}
	record := brokercontracts.RequestEvidence{
		RequestId: "retained-planning-request", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"PublishPlan"}, Plan: &candidate,
	}
	err := broker.WithGovernedRecords(ctx, filepath.Join(t.TempDir(), "records.sqlite"),
		func(ctx context.Context, edge *gateway.OperationGateway) error {
			select {
			case edge.Records.Update <- &brokercontracts.ProjectRecordUpdate{Caller: caller, Planning: &record}:
			case <-ctx.Done():
				return ctx.Err()
			}
			select {
			case receipt := <-edge.Records.Commit:
				if receipt == nil || !receipt.Committed {
					return fmt.Errorf("seed retained Planning record: receipt %+v", receipt)
				}
			case <-ctx.Done():
				return ctx.Err()
			}

			reply, err := edge.ContinuePlanning(ctx, caller, contracts.ContinuePlanning{RequestId: record.RequestId})
			if err != nil {
				return fmt.Errorf("continue authenticated retained save: %w", err)
			}
			if reply.RequestId != record.RequestId || reply.Outcome != "plan" || reply.ReturnedPlan == nil {
				return fmt.Errorf("expected exact retained plan and request ID, got %+v", reply)
			}
			if len(reply.ReturnedPlan.Tasks) != 2 || reply.ReturnedPlan.Tasks[0].SourceElement != "CheckInputs" ||
				reply.ReturnedPlan.Tasks[1].SourceElement != "PublishPlan" ||
				!reflect.DeepEqual([]string(reply.ReturnedPlan.Tasks[1].Prerequisites), []string{"CheckInputs"}) {
				return fmt.Errorf("reply changed the retained task order or prerequisites: %+v", reply.ReturnedPlan)
			}

			select {
			case edge.Records.Selection <- &brokercontracts.RecordSelection{Caller: caller, RequestId: &record.RequestId}:
			case <-ctx.Done():
				return ctx.Err()
			}
			select {
			case stored := <-edge.Records.Records:
				want := record
				want.Closed = true
				if stored == nil || stored.Planning == nil || !reflect.DeepEqual(*stored.Planning, want) {
					return fmt.Errorf("returned a plan before durably committing the exact completed record: %+v", stored)
				}
			case <-ctx.Done():
				return ctx.Err()
			}
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
}
