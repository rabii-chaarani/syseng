package broker_test

import (
	"context"
	"database/sql"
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

func TestGovernedPlanningRecoversOriginalNonCommitAfterRestart(t *testing.T) {
	checkGovernedPlanningRecoversOriginalNonCommit(t, true)
}

func TestGovernedPlanningRecoversOriginalNonCommitWithLiveOwner(t *testing.T) {
	checkGovernedPlanningRecoversOriginalNonCommit(t, false)
}

func checkGovernedPlanningRecoversOriginalNonCommit(t *testing.T, restart bool) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "records.sqlite")
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "recovered-request", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"PublishPlan"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "PublishPlan"}}},
	}
	request := contracts.ContinuePlanning{RequestId: record.RequestId}
	var originalDetail, originalEffect string
	restoreThenRetry := func(ctx context.Context, edge *gateway.OperationGateway) error {
		reply, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil {
			return err
		}
		if err := assertRecoveredPlanningBlocker(reply, record.RequestId, originalDetail); err != nil {
			return err
		}
		current, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
		if err != nil {
			return err
		}
		if current.Planning.Closed || current.PlanningSaveRead.CurrentCheckpoint.Original.EffectId != originalEffect {
			return errors.New("reconciliation issued a new save or closed the retained request")
		}
		retried, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil {
			return fmt.Errorf("retry the settled non-commit: %w", err)
		}
		if retried.RequestId != request.RequestId || retried.Outcome != "plan" || retried.ReturnedPlan == nil ||
			len(retried.ReturnedPlan.Tasks) != 1 || retried.ReturnedPlan.Tasks[0].SourceElement != "PublishPlan" {
			return fmt.Errorf("retry failed to return the original candidate on the same request: %+v", retried)
		}
		closed, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
		if err != nil {
			return err
		}
		if !closed.Planning.Closed || closed.PlanningSaveRead.CurrentCheckpoint.Original.EffectId == originalEffect {
			return errors.New("the authorized retry did not commit as a new effect")
		}
		return nil
	}
	if err := broker.WithGovernedRecords(ctx, path, func(ctx context.Context, edge *gateway.OperationGateway) error {
		select {
		case edge.Records.Update <- &brokercontracts.ProjectRecordUpdate{Caller: caller, Planning: &record}:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case receipt := <-edge.Records.Commit:
			if receipt == nil || !receipt.Committed {
				return errors.New("seed did not create the retained request")
			}
		case <-ctx.Done():
			return ctx.Err()
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			return err
		}
		defer db.Close()
		if _, err := db.ExecContext(ctx, `CREATE TRIGGER stop_planning_completion BEFORE UPDATE ON project_records
			WHEN NEW.record_type = 'planning' BEGIN SELECT RAISE(ABORT, '  controlled planning blocker  '); END`); err != nil {
			return err
		}
		_, raw := db.ExecContext(ctx, "UPDATE project_records SET payload = payload WHERE record_type = 'planning'")
		if raw == nil {
			return errors.New("SQLite did not report the controlled rollback diagnostic")
		}
		originalDetail = raw.Error()
		reply, err := edge.ContinuePlanning(ctx, caller, request)
		if err != nil {
			return err
		}
		if err := assertRecoveredPlanningBlocker(reply, record.RequestId, originalDetail); err != nil {
			return err
		}
		current, err := readPlanningRecoveryFixture(ctx, edge, caller, record.RequestId)
		if err != nil {
			return err
		}
		originalEffect = current.PlanningSaveRead.CurrentCheckpoint.Original.EffectId
		if !restart {
			if _, err := db.ExecContext(ctx, "DROP TRIGGER stop_planning_completion"); err != nil {
				return err
			}
			return restoreThenRetry(ctx, edge)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if !restart {
		return
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, "DROP TRIGGER stop_planning_completion")
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	if err := broker.WithGovernedRecords(ctx, path, restoreThenRetry); err != nil {
		t.Fatal(err)
	}
}

func assertRecoveredPlanningBlocker(reply contracts.PlanningReply, id, detail string) error {
	if reply.RequestId != id || reply.Outcome != "saveBlocker" || reply.ReturnedPlan != nil ||
		len(reply.Details) != 1 || reply.Details[0] != detail {
		return fmt.Errorf("planning blocker was changed or the candidate escaped: %+v, original diagnostic %q", reply, detail)
	}
	return nil
}

func readPlanningRecoveryFixture(ctx context.Context, edge *gateway.OperationGateway, caller contracts.AuthenticatedCaller, id string) (*brokercontracts.ProjectRecordsResult, error) {
	select {
	case edge.Records.Selection <- &brokercontracts.RecordSelection{Caller: caller, RequestId: &id}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case stored := <-edge.Records.Records:
		if stored == nil || stored.Planning == nil || stored.PlanningSaveRead == nil || stored.PlanningSaveRead.CurrentCheckpoint == nil {
			return nil, errors.New("the original planning checkpoint is missing")
		}
		return stored, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
