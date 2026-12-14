package broker_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	syseng "github.com/rabii-chaarani/syseng/src/Syseng"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	planningOwner "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestPlanningConnectionDispatchesUnknownContinuation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	connections := syseng.NewConnections()
	caller := contracts.AuthenticatedCaller{
		PrincipalId: "engineer-1",
		ProjectId:   "project-1",
		Role:        contracts.CallerRoleEngineer,
	}
	path := filepath.Join(t.TempDir(), "records.sqlite")
	operationDone := make(chan error, 1)
	go func() {
		operationDone <- broker.WithGovernedRecords(ctx, path, func(ctx context.Context, operationGateway *gateway.OperationGateway) error {
			if err := broker.DispatchContinuePlanning(ctx, connections.SysengBrokerEngineerWorkflows, caller, operationGateway); err != nil {
				return err
			}
			requestID := "unknown-request"
			select {
			case operationGateway.Records.Selection <- &brokercontracts.RecordSelection{Caller: caller, RequestId: &requestID}:
			case <-ctx.Done():
				return ctx.Err()
			}
			select {
			case result := <-operationGateway.Records.Records:
				if result == nil || result.Planning != nil {
					return fmt.Errorf("unknown continuation changed or exposed a planning record: %+v", result)
				}
			case <-ctx.Done():
				return ctx.Err()
			}
			select {
			case receipt := <-operationGateway.Records.Commit:
				return fmt.Errorf("unknown continuation produced a commit receipt: %+v", receipt)
			default:
			}
			return nil
		})
	}()

	select {
	case connections.SysengEngineerCliWorkflows.Request <- contracts.ContinuePlanning{RequestId: "unknown-request"}:
	case <-ctx.Done():
		t.Fatalf("engineer workflow did not accept the call: %v", ctx.Err())
	}
	select {
	case err := <-operationDone:
		t.Fatalf("governed-records production path ended before reply: %v", err)
	case reply := <-connections.SysengEngineerCliWorkflows.Reply:
		planningReply, ok := reply.(contracts.PlanningReply)
		if !ok {
			t.Fatalf("engineer workflow returned %T, want PlanningReply", reply)
		}
		if planningReply.RequestId != "unknown-request" || planningReply.Outcome != "refused" ||
			planningReply.ReturnedPlan != nil || len(planningReply.Details) != 0 {
			t.Fatalf("planning reply = %+v, want refusal for the same request with no plan or details", planningReply)
		}
	case <-ctx.Done():
		t.Fatalf("planning endpoint did not stage the modeled refusal: %v", ctx.Err())
	}
	if err := <-operationDone; err != nil {
		t.Fatalf("governed-records operation: %v", err)
	}
}

func TestPlanningOwnerRepeatedUnknownContinuationUsesNoRecords(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	dispatch := make(chan brokercontracts.WorkflowDispatch, 2)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 2)
	selections := make(chan *brokercontracts.RecordSelection, 1)
	updates := make(chan *brokercontracts.ProjectRecordUpdate, 1)
	port := brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatch, Staged: staged, RecordSelection: selections, RecordUpdate: updates,
	}
	caller := contracts.AuthenticatedCaller{
		PrincipalId: "engineer-1", ProjectId: "project-1", Role: contracts.CallerRoleEngineer,
	}
	request := contracts.ContinuePlanning{RequestId: "unknown-request"}
	for _, invocation := range []string{"refusal-1", "refusal-2"} {
		dispatch <- brokercontracts.WorkflowDispatch{InvocationId: invocation, Caller: caller, Request: request}
	}
	close(dispatch)

	if err := planningOwner.RunPlanningOperationOwner(ctx, port); err != nil {
		t.Fatalf("Planning owner: %v", err)
	}
	if len(staged) != 2 {
		t.Fatalf("Planning owner staged %d replies, want two", len(staged))
	}
	for range 2 {
		result := <-staged
		if result == nil {
			t.Fatal("Planning owner staged an empty result")
		}
		reply, ok := result.Reply.(contracts.PlanningReply)
		if !ok || reply.RequestId != request.RequestId || reply.Outcome != "refused" ||
			reply.ReturnedPlan != nil || len(reply.Details) != 0 || len(result.Effects) != 0 {
			t.Fatalf("Planning result = %+v, want refusal for %s with no plan, details, or effects", result, request.RequestId)
		}
	}
	if len(selections) != 0 || len(updates) != 0 {
		t.Fatalf("Planning owner made %d record selections and %d updates", len(selections), len(updates))
	}
}

func TestContinuePlanningRejectsInvalidCallerBeforeDispatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	dispatch := make(chan brokercontracts.WorkflowDispatch, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	selection := make(chan *brokercontracts.RecordSelection, 1)
	result := make(chan *brokercontracts.ProjectRecordsResult, 1)
	operationGateway := &gateway.OperationGateway{
		Plans: brokercontracts.WorkflowDispatchPortPeer{Dispatch: dispatch, Staged: staged},
		Records: brokercontracts.ProjectRecordsPortPeer{
			Selection: selection,
			Records:   result,
		},
	}
	caller := contracts.AuthenticatedCaller{
		PrincipalId: "agent-1",
		ProjectId:   "project-1",
		Role:        contracts.CallerRoleAgent,
	}
	_, err := operationGateway.ContinuePlanning(ctx, caller, contracts.ContinuePlanning{RequestId: "unknown-request"})
	if err == nil {
		t.Fatal("agent caller was admitted to the engineer planning boundary")
	}
	if len(dispatch) != 0 || len(selection) != 0 {
		t.Fatalf("invalid caller caused dispatch=%d record selections=%d", len(dispatch), len(selection))
	}
}
