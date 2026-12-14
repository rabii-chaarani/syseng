package broker_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	syseng "github.com/rabii-chaarani/syseng/src/Syseng"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestGovernedPlanningRecoversPublishedCommitAcrossRestart(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "published-before-restart", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"Prepare", "Publish"},
		Plan: &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{
			{SourceElement: "Prepare"}, {SourceElement: "Publish"},
		}},
	}
	path := filepath.Join(t.TempDir(), "records.sqlite")
	request := contracts.ContinuePlanning{RequestId: record.RequestId}
	var original brokercontracts.PlanningSaveExchange
	var queuedID string

	connections := syseng.NewConnections()
	stopped := make(chan error, 1)
	edgeReady := make(chan *gateway.OperationGateway, 1)
	staged, releaseStage := make(chan struct{}), make(chan struct{})
	queued, releaseQueue := make(chan struct{}), make(chan struct{})
	go func() {
		stopped <- broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
			select {
			case edge.Records.Update <- &brokercontracts.ProjectRecordUpdate{Caller: caller, Planning: &record}:
			case <-ctx.Done():
				return ctx.Err()
			}
			select {
			case ack := <-edge.Records.Commit:
				if ack == nil || !ack.Committed {
					return errors.New("seed open Planning request")
				}
			case <-ctx.Done():
				return ctx.Err()
			}

			db, err := sql.Open("sqlite", path)
			if err != nil {
				return err
			}
			defer db.Close()
			if _, err := db.ExecContext(ctx, `CREATE TRIGGER interrupt_owner_application BEFORE INSERT ON project_records
				WHEN NEW.record_type = 'planning-save-application'
				BEGIN SELECT RAISE(ABORT, 'controlled application interruption'); END`); err != nil {
				return err
			}
			relayCtx, stopRelay := context.WithCancel(ctx)
			defer stopRelay()
			edge.Plans.Staged = delayPlanningPortResponse(relayCtx, edge.Plans.Staged, 1, staged, releaseStage)
			// Checkpoint, save, then the queue append that precedes actual delivery.
			edge.Records.Commit = delayPlanningPortResponse(relayCtx, edge.Records.Commit, 3, queued, releaseQueue)
			edgeReady <- edge
			if err := broker.DispatchContinuePlanning(ctx, connections.SysengBrokerEngineerWorkflows, caller, edge); err == nil {
				return errors.New("owner application persisted before restart")
			}
			current, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
			if err != nil {
				return err
			}
			if current.Planning == nil || !current.Planning.Closed || current.PlanningSaveRead == nil ||
				current.PlanningSaveRead.CurrentCheckpoint == nil {
				return errors.New("the original committed plan and fence were not durable")
			}
			checkpoint := current.PlanningSaveRead.CurrentCheckpoint
			original = checkpoint.Original
			if len(checkpoint.QueuedDispatches) != 1 || checkpoint.QueuedDispatches[0].Caller != caller {
				return errors.New("the authenticated waiter was not durably queued before caller delivery")
			}
			queuedID = checkpoint.QueuedDispatches[0].InvocationId
			_, err = db.ExecContext(ctx, "DROP TRIGGER interrupt_owner_application")
			return err
		})
	}()
	select {
	case connections.SysengEngineerCliWorkflows.Request <- request:
	case err := <-stopped:
		t.Fatalf("broker stopped before admitting the authenticated caller: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case <-staged:
	case err := <-stopped:
		t.Fatalf("broker stopped before staging the plan: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	edge := <-edgeReady
	waitCtx, cancelWait := context.WithCancel(ctx)
	defer cancelWait()
	waiting := make(chan error, 1)
	go func() {
		_, err := edge.ContinuePlanning(waitCtx, caller, request)
		waiting <- err
	}()
	close(releaseStage)
	select {
	case <-queued:
		close(releaseQueue)
	case err := <-waiting:
		t.Fatalf("the waiter was released before original publication: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case observed := <-connections.SysengEngineerCliWorkflows.Reply:
		reply, ok := observed.(contracts.PlanningReply)
		if !ok || reply.RequestId != record.RequestId || reply.Outcome != "plan" || reply.ReturnedPlan == nil ||
			len(reply.ReturnedPlan.Tasks) != 2 || reply.ReturnedPlan.Tasks[0].SourceElement != "Prepare" ||
			reply.ReturnedPlan.Tasks[1].SourceElement != "Publish" {
			t.Fatalf("the authenticated caller did not receive the original ordered plan: %+v", observed)
		}
	case err := <-stopped:
		t.Fatalf("broker stopped before actual delivery: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
	cancelWait()
	if err := <-waiting; !errors.Is(err, context.Canceled) {
		t.Fatalf("the interrupted caller was released without durable application: %v", err)
	}

	if err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
		reply, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil || reply.Outcome != "refused" || reply.RequestId != request.RequestId || reply.ReturnedPlan != nil {
			return fmt.Errorf("restored publication did not close the original request: %+v, %v", reply, err)
		}
		current, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
		if err != nil {
			return err
		}
		if !brokercontracts.SamePlanningSaveExchange(current.PlanningSaveRead.CurrentCheckpoint.Original, original) {
			return errors.New("recovery dispatched another save after actual delivery")
		}
		query := &brokercontracts.PlanningSaveRead{
			Exchange: brokercontracts.EvidenceExchange{InvocationId: "verify-restored", RequestId: "reconciliation"},
			Original: original,
		}
		select {
		case edge.Records.Selection <- &brokercontracts.RecordSelection{Caller: caller, PlanningSaveRead: query}:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case result := <-edge.Records.Records:
			if result == nil || result.PlanningSaveRead == nil || result.PlanningSaveRead.OwnerApplication == nil {
				return errors.New("the independently read owner application is missing")
			}
			applied := result.PlanningSaveRead.OwnerApplication
			if len(applied.PendingRetries) != 0 || len(applied.RefusedRetries) != 1 ||
				applied.RefusedRetries[0].InvocationId != queuedID ||
				applied.RefusedRetries[0].Recipient != caller.PrincipalId ||
				applied.RefusedRetries[0].RequestIdentity != record.RequestId {
				return fmt.Errorf("wrong durable queue disposition: %+v", applied)
			}
		case <-ctx.Done():
			return ctx.Err()
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			return err
		}
		defer db.Close()
		var applications int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_records
			WHERE project_id = ? AND record_key = ? AND record_type = 'planning-save-application'`,
			caller.ProjectId, original.EffectId).Scan(&applications); err != nil || applications != 1 {
			return fmt.Errorf("original owner application count = %d, %v", applications, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
