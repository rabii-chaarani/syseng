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

func seedPlanningDeliveryFixture(ctx context.Context, edge *gateway.OperationGateway, caller contracts.AuthenticatedCaller, record *brokercontracts.RequestEvidence) error {
	select {
	case edge.Records.Update <- &brokercontracts.ProjectRecordUpdate{Caller: caller, Planning: record}:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case ack := <-edge.Records.Commit:
		if ack == nil || !ack.Committed {
			return fmt.Errorf("seed rejected: %+v", ack)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestGovernedPlanningObservedPlanSurvivesCallerCancellation(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "cancel-after-observed", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"Publish"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "Publish"}}},
	}
	request := contracts.ContinuePlanning{RequestId: record.RequestId}
	if err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
		if err := seedPlanningDeliveryFixture(ctx, edge, caller, &record); err != nil {
			return err
		}
		connections := syseng.NewConnections()
		relayCtx, stopRelay := context.WithCancel(ctx)
		defer stopRelay()
		staged, releaseStage := make(chan struct{}), make(chan struct{})
		acked, releaseAck := make(chan struct{}), make(chan struct{})
		edge.Plans.Staged = delayPlanningPortResponse(relayCtx, edge.Plans.Staged, 1, staged, releaseStage)
		edge.Records.Commit = delayPlanningPortResponse(relayCtx, edge.Records.Commit, 3, acked, releaseAck)
		callCtx, cancelCall := context.WithCancel(ctx)
		defer cancelCall()
		dispatched := make(chan error, 1)
		go func() {
			dispatched <- broker.DispatchContinuePlanning(callCtx, connections.SysengBrokerEngineerWorkflows, caller, edge)
		}()
		select {
		case connections.SysengEngineerCliWorkflows.Request <- request:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case <-staged:
		case <-ctx.Done():
			return ctx.Err()
		}
		waitCtx, cancelWait := context.WithCancel(ctx)
		defer cancelWait()
		waited := make(chan error, 1)
		go func() {
			_, err := edge.ContinuePlanning(waitCtx, caller, request)
			waited <- err
		}()
		close(releaseStage)
		select {
		case <-acked:
		case err := <-waited:
			return fmt.Errorf("queue exited before the held acknowledgement: %w", err)
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case value := <-connections.SysengEngineerCliWorkflows.Reply:
			reply, ok := value.(contracts.PlanningReply)
			if !ok || reply.RequestId != request.RequestId || reply.Outcome != "plan" || reply.ReturnedPlan == nil {
				return fmt.Errorf("original caller did not receive committed plan: %+v", value)
			}
		case <-ctx.Done():
			return ctx.Err()
		}
		cancelCall()
		close(releaseAck)
		var deliveryErr error
		select {
		case deliveryErr = <-dispatched:
		case <-ctx.Done():
			return ctx.Err()
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			return err
		}
		defer db.Close()
		var count int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_records
			WHERE project_id = ? AND record_type = 'planning-save-publication'`,
			caller.ProjectId).Scan(&count); err != nil {
			return err
		}
		if count != 1 || deliveryErr != nil {
			return fmt.Errorf("authenticated caller received its exact plan before canceling, but publication count = %d; dispatcher returned %v", count, deliveryErr)
		}
		select {
		case err := <-waited:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}); err != nil {
		t.Fatal(err)
	}
}

func TestGovernedPlanningDelayedBlockerCannotSettleNewerEffect(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "late-original-blocker", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"Publish"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "Publish"}}},
	}
	request := contracts.ContinuePlanning{RequestId: record.RequestId}
	if err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
		if err := seedPlanningDeliveryFixture(ctx, edge, caller, &record); err != nil {
			return err
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			return err
		}
		defer db.Close()
		if _, err := db.ExecContext(ctx, `CREATE TRIGGER repeated_save_blocker BEFORE UPDATE ON project_records
			WHEN NEW.record_type = 'planning'
			BEGIN SELECT RAISE(ABORT, 'repeated controlled write refusal'); END`); err != nil {
			return err
		}
		connections := syseng.NewConnections()
		relayCtx, stopRelay := context.WithCancel(ctx)
		defer stopRelay()
		staged, releaseStage := make(chan struct{}), make(chan struct{})
		edge.Plans.Staged = delayPlanningPortResponse(relayCtx, edge.Plans.Staged, 1, staged, releaseStage)
		dispatched := make(chan error, 1)
		go func() {
			dispatched <- broker.DispatchContinuePlanning(ctx, connections.SysengBrokerEngineerWorkflows, caller, edge)
		}()
		select {
		case connections.SysengEngineerCliWorkflows.Request <- request:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case <-staged:
			close(releaseStage)
		case <-ctx.Done():
			return ctx.Err()
		}
		recovered, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil || recovered.Outcome != "saveBlocker" {
			return fmt.Errorf("new read did not settle original definitive non-commit: %+v, %v", recovered, err)
		}
		previous, err := readPlanningRecoveryFixture(ctx, edge, caller, request.RequestId)
		if err != nil {
			return err
		}
		prior := previous.PlanningSaveRead.CurrentCheckpoint.Original.EffectId
		newer, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil || newer.Outcome != "saveBlocker" || len(newer.Details) != 1 {
			return fmt.Errorf("new save did not stage another legitimate blocker: %+v, %v", newer, err)
		}
		current, err := readPlanningRecoveryFixture(ctx, edge, caller, request.RequestId)
		if err != nil {
			return err
		}
		next := current.PlanningSaveRead.CurrentCheckpoint.Original.EffectId
		if prior == next {
			return errors.New("fixture never admitted a second effect")
		}
		applied := func() (int, error) {
			var count int
			err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_records
				WHERE project_id = ? AND record_type = 'planning-save-application' AND record_key = ?`,
				caller.ProjectId, next).Scan(&count)
			return count, err
		}
		if count, err := applied(); err != nil || count != 0 {
			return fmt.Errorf("newer effect application before old publication = %d, %v", count, err)
		}
		select {
		case value := <-connections.SysengEngineerCliWorkflows.Reply:
			reply, ok := value.(contracts.PlanningReply)
			if !ok || reply.RequestId != request.RequestId || reply.Outcome != "saveBlocker" ||
				len(reply.Details) != 1 || reply.Details[0] != newer.Details[0] {
				return fmt.Errorf("the delayed original reply was not identical to the newly staged one: %+v", value)
			}
		case <-ctx.Done():
			return ctx.Err()
		}
		var callbackErr error
		select {
		case callbackErr = <-dispatched:
		case <-ctx.Done():
			return ctx.Err()
		}
		if count, err := applied(); err != nil || count != 0 || callbackErr == nil {
			return fmt.Errorf("genuine delivery of original effect %s applied newer undelivered effect %s: rows = %d, database error = %v, callback error = %v", prior, next, count, err, callbackErr)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestGovernedPlanningReplaysTheSameDeliveryCallbackAfterApplicationFailure(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "repeat-exact-delivery", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"Publish"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "Publish"}}},
	}
	request := contracts.ContinuePlanning{RequestId: record.RequestId}
	if err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
		if err := seedPlanningDeliveryFixture(ctx, edge, caller, &record); err != nil {
			return err
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			return err
		}
		defer db.Close()
		if _, err := db.ExecContext(ctx, `CREATE TRIGGER abort_delivery_application BEFORE INSERT ON project_records
			WHEN NEW.record_type = 'planning-save-application'
			BEGIN SELECT RAISE(ABORT, 'controlled application interruption'); END`); err != nil {
			return err
		}
		reply, observed, err := edge.ContinuePlanningForDelivery(ctx, caller, request)
		if err != nil || reply.Outcome != "plan" || observed == nil {
			return fmt.Errorf("stage an effect-bound delivery callback: %+v, %v", reply, err)
		}
		if err := observed(ctx, reply); err == nil {
			return errors.New("the interrupted owner application unexpectedly succeeded")
		}
		if _, err := db.ExecContext(ctx, "DROP TRIGGER abort_delivery_application"); err != nil {
			return err
		}
		if err := observed(ctx, reply); err != nil {
			return fmt.Errorf("replaying the same bound delivery callback: %w", err)
		}
		closed, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil || closed.Outcome != "refused" || closed.RequestId != request.RequestId || closed.ReturnedPlan != nil {
			return fmt.Errorf("replayed delivery did not durably close the same request: %+v, %v", closed, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestGovernedPlanningPublishesAfterAnotherCallerCancelsARecordRead(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "publish-after-canceled-read", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"Publish"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "Publish"}}},
	}
	request := contracts.ContinuePlanning{RequestId: record.RequestId}
	err := broker.WithGovernedRecords(ctx, filepath.Join(t.TempDir(), "records.sqlite"), func(ctx context.Context, edge *gateway.OperationGateway) error {
		if err := seedPlanningDeliveryFixture(ctx, edge, caller, &record); err != nil {
			return err
		}
		plan, delivered, err := edge.ContinuePlanningForDelivery(ctx, caller, request)
		if err != nil || plan.Outcome != "plan" || delivered == nil {
			return fmt.Errorf("stage the authenticated caller's plan: %+v, %v", plan, err)
		}
		originalSelect := edge.Records.Selection
		originalReply := edge.Records.Records
		selectRelay := make(chan *brokercontracts.RecordSelection)
		selected := make(chan struct{})
		edge.Records.Selection = selectRelay
		edge.Records.Records = make(chan *brokercontracts.ProjectRecordsResult)
		go func() {
			select {
			case <-ctx.Done():
				return
			case selection := <-selectRelay:
				select {
				case <-ctx.Done():
					return
				case originalSelect <- selection:
					close(selected)
				}
			}
		}()
		readCtx, cancelRead := context.WithCancel(ctx)
		defer cancelRead()
		readDone := make(chan error, 1)
		go func() {
			_, err := edge.ContinuePlanning(readCtx, caller, contracts.ContinuePlanning{RequestId: "another-request"})
			readDone <- err
		}()
		select {
		case <-selected:
			cancelRead()
		case <-ctx.Done():
			return ctx.Err()
		}
		if err := <-readDone; !errors.Is(err, context.Canceled) {
			return fmt.Errorf("canceled record read: %v", err)
		}
		edge.Records.Selection = originalSelect
		edge.Records.Records = originalReply
		if err := delivered(ctx, plan); err != nil {
			return fmt.Errorf("the completed delivery could not persist after the other read was canceled: %w", err)
		}
		reply, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil || reply.Outcome != "refused" || reply.RequestId != request.RequestId {
			return fmt.Errorf("published caller did not observe durable closure: %+v, %v", reply, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
