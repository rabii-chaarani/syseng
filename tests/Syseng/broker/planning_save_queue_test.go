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

func TestGovernedPlanningRefusesDurablyQueuedCallAfterDelivery(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "queued-save", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"PublishPlan"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "PublishPlan"}}},
	}
	err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
		seed := func(scope contracts.AuthenticatedCaller) error {
			select {
			case edge.Records.Update <- &brokercontracts.ProjectRecordUpdate{Caller: scope, Planning: &record}:
			case <-ctx.Done():
				return ctx.Err()
			}
			select {
			case receipt := <-edge.Records.Commit:
				if receipt == nil || !receipt.Committed {
					return errors.New("fixture could not seed the open retained request")
				}
			case <-ctx.Done():
				return ctx.Err()
			}
			return nil
		}
		if err := seed(caller); err != nil {
			return err
		}
		request := contracts.ContinuePlanning{RequestId: record.RequestId}
		delivered, observe, err := edge.ContinuePlanningForDelivery(ctx, caller, request)
		if err != nil || delivered.Outcome != "plan" || delivered.ReturnedPlan == nil || observe == nil {
			return fmt.Errorf("original save did not produce the exact staged plan: %+v, %v", delivered, err)
		}
		other := caller
		other.ProjectId = "another-project"
		if err := seed(other); err != nil {
			return err
		}
		otherReply, err := edge.ContinuePlanning(ctx, other, request)
		if err != nil || otherReply.Outcome != "plan" {
			return fmt.Errorf("seed second scoped original effect with the same principal and request: %v", err)
		}
		queued, relay := make(chan struct{}), make(chan struct{})
		relayCtx, stopRelay := context.WithCancel(ctx)
		defer stopRelay()
		edge.Records.Commit = delayPlanningPortResponse(relayCtx, edge.Records.Commit, 1, queued, relay)
		type continuationResult struct {
			reply contracts.PlanningReply
			err   error
		}
		result := make(chan continuationResult, 1)
		go func() {
			reply, err := edge.ContinuePlanning(ctx, caller, request)
			result <- continuationResult{reply, err}
		}()
		select {
		case ready := <-result:
			return fmt.Errorf("queued continuation completed before original delivery: %+v, %v", ready.reply, ready.err)
		case <-ctx.Done():
			return ctx.Err()
		case <-queued:
			close(relay)
		}
		if err := observe(ctx, delivered); err != nil {
			return err
		}
		settled, err := readPlanningRecoveryFixture(ctx, edge, caller, request.RequestId)
		if err != nil {
			return err
		}
		captured := settled.PlanningSaveRead.CurrentCheckpoint.QueuedDispatches
		if len(captured) != 1 || captured[0].Caller != caller {
			return errors.New("application did not preserve the durable authenticated queue")
		}
		retained, ok := captured[0].Request.(contracts.ContinuePlanning)
		if !ok || retained.RequestId != request.RequestId || len(retained.Corrections) != 0 {
			return errors.New("application did not preserve the exact original continuation")
		}
		select {
		case ready := <-result:
			if ready.err != nil || ready.reply.Outcome != "refused" ||
				ready.reply.RequestId != record.RequestId || ready.reply.ReturnedPlan != nil {
				return fmt.Errorf("queued continuation did not receive the exact closure refusal: %+v, %v", ready.reply, ready.err)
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
