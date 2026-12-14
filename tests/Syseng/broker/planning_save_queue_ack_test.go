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

func TestGovernedPlanningSettlesAfterCanceledQueueAcknowledgement(t *testing.T) {
	checkPlanningSettlesAfterInterruptedQueue(t, false)
}

func TestGovernedPlanningSettlesAfterCanceledOwnerQueueAcknowledgement(t *testing.T) {
	checkPlanningSettlesAfterInterruptedQueue(t, true)
}

func checkPlanningSettlesAfterInterruptedQueue(t *testing.T, holdOwnerReceipt bool) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "queue-ack-lost", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"PublishPlan"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "PublishPlan"}}},
	}
	request := contracts.ContinuePlanning{RequestId: record.RequestId}
	path := filepath.Join(t.TempDir(), "records.sqlite")
	err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
		if err := seedPlanningDeliveryFixture(ctx, edge, caller, &record); err != nil {
			return err
		}
		delivered, observe, err := edge.ContinuePlanningForDelivery(ctx, caller, request)
		if err != nil || delivered.Outcome != "plan" || delivered.ReturnedPlan == nil || observe == nil {
			return fmt.Errorf("stage original plan: %+v, %v", delivered, err)
		}
		before, err := readPlanningRecoveryFixture(ctx, edge, caller, request.RequestId)
		if err != nil {
			return err
		}
		original := before.PlanningSaveRead.CurrentCheckpoint.Original
		committed, release := make(chan struct{}), make(chan struct{})
		relayCtx, stopRelay := context.WithCancel(ctx)
		defer stopRelay()
		if holdOwnerReceipt {
			owner := edge.Plans.CommitReceipt
			held := make(chan *brokercontracts.StoreReceipt)
			edge.Plans.CommitReceipt = held
			go forwardPlanningReceiptsAfter(relayCtx, held, owner, release)
			edge.Records.Commit = signalFirstForwardedPlanningReceipt(relayCtx, edge.Records.Commit, committed)
		} else {
			edge.Records.Commit = delayPlanningPortResponse(relayCtx, edge.Records.Commit, 1, committed, release)
		}
		waitCtx, cancelWait := context.WithCancel(ctx)
		defer cancelWait()
		waiting := make(chan error, 1)
		go func() {
			_, err := edge.ContinuePlanning(waitCtx, caller, request)
			waiting <- err
		}()
		select {
		case <-committed:
			cancelWait()
		case err := <-waiting:
			return fmt.Errorf("queue returned before SQLite committed its append: %w", err)
		case <-ctx.Done():
			return ctx.Err()
		}
		if err := <-waiting; !errors.Is(err, context.Canceled) {
			return fmt.Errorf("waiting caller did not observe the cancellation: %v", err)
		}
		close(release)
		if err := observe(ctx, delivered); err != nil {
			return fmt.Errorf("delivered plan could not settle with the current durable queue: %w", err)
		}
		reply, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil || reply.Outcome != "refused" || reply.RequestId != request.RequestId || reply.ReturnedPlan != nil {
			return fmt.Errorf("the very next continuation did not observe closure: %+v, %v", reply, err)
		}
		after, err := readPlanningRecoveryFixture(ctx, edge, caller, request.RequestId)
		if err != nil {
			return err
		}
		checkpoint := after.PlanningSaveRead.CurrentCheckpoint
		if !brokercontracts.SamePlanningSaveExchange(checkpoint.Original, original) || len(checkpoint.QueuedDispatches) != 1 ||
			checkpoint.QueuedDispatches[0].Caller != caller {
			return errors.New("recovery replaced the effect or lost the durably queued authenticated dispatch")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func signalFirstForwardedPlanningReceipt(ctx context.Context, source <-chan *brokercontracts.StoreReceipt, forwarded chan<- struct{}) <-chan *brokercontracts.StoreReceipt {
	relay := make(chan *brokercontracts.StoreReceipt)
	go func() {
		defer close(relay)
		select {
		case <-ctx.Done():
			return
		case receipt, ok := <-source:
			if !ok {
				return
			}
			select {
			case <-ctx.Done():
				return
			case relay <- receipt:
				close(forwarded)
			}
		}
		relayPlanningReceipts(ctx, source, relay)
	}()
	return relay
}

func forwardPlanningReceiptsAfter(ctx context.Context, source <-chan *brokercontracts.StoreReceipt, destination chan<- *brokercontracts.StoreReceipt, release <-chan struct{}) {
	select {
	case <-ctx.Done():
	case <-release:
		relayPlanningReceipts(ctx, source, destination)
	}
}

func relayPlanningReceipts(ctx context.Context, source <-chan *brokercontracts.StoreReceipt, destination chan<- *brokercontracts.StoreReceipt) {
	for {
		select {
		case <-ctx.Done():
			return
		case receipt, ok := <-source:
			if !ok {
				return
			}
			select {
			case <-ctx.Done():
				return
			case destination <- receipt:
			}
		}
	}
}
