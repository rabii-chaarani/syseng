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

func TestGovernedPlanningClosesAfterObservedLocalDelivery(t *testing.T) {
	t.Run("durable application", func(t *testing.T) { checkGovernedPlanningDelivery(t, false) })
	t.Run("failed application and replay", func(t *testing.T) { checkGovernedPlanningDelivery(t, true) })
}

func checkGovernedPlanningDelivery(t *testing.T, failApplication bool) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "delivery", CallerId: caller.PrincipalId, ModelRevision: "original",
		ScenarioSelections: []string{"PublishPlan"},
		Plan:               &brokercontracts.ImplementationPlan{Tasks: []brokercontracts.ImplementationTask{{SourceElement: "PublishPlan"}}},
	}
	path := filepath.Join(t.TempDir(), "records.sqlite")
	connections := syseng.NewConnections()
	firstObserved := make(chan contracts.PlanningReply, 1)
	done := make(chan error, 1)
	go func() {
		done <- broker.WithGovernedRecords(ctx, path,
			func(ctx context.Context, edge *gateway.OperationGateway) error {
				select {
				case edge.Records.Update <- &brokercontracts.ProjectRecordUpdate{Caller: caller, Planning: &record}:
				case <-ctx.Done():
					return ctx.Err()
				}
				select {
				case stored := <-edge.Records.Commit:
					if stored == nil || !stored.Committed {
						return fmt.Errorf("seed the retained plan: %+v", stored)
					}
				case <-ctx.Done():
					return ctx.Err()
				}
				db, err := sql.Open("sqlite", path)
				if err != nil {
					return err
				}
				defer db.Close()
				// An unreadable current rule row must not prevent a retained save or closed-ID refusal.
				if _, err := db.ExecContext(ctx, `INSERT INTO project_records
					(project_id, principal_id, role, record_type, record_key, payload)
					VALUES (?, '', '', 'planning-rules', 'current', ?)`, caller.ProjectId, []byte{0xff}); err != nil {
					return err
				}
				if failApplication {
					if _, err := db.ExecContext(ctx, `CREATE TRIGGER stop_owner_application BEFORE INSERT ON project_records
						WHEN NEW.record_type = 'planning-save-application'
						BEGIN SELECT RAISE(ABORT, 'controlled owner application failure'); END`); err != nil {
						return err
					}
					err = broker.DispatchContinuePlanning(ctx, connections.SysengBrokerEngineerWorkflows, caller, edge)
					if err == nil {
						return errors.New("the controlled owner application unexpectedly persisted")
					}
					unresolved, err := edge.ContinuePlanning(ctx, caller, contracts.ContinuePlanning{RequestId: record.RequestId})
					if err == nil || unresolved.ReturnedPlan != nil {
						return fmt.Errorf("the tentative owner transition released the fence: %+v, %v", unresolved, err)
					}
					if _, err := db.ExecContext(ctx, "DROP TRIGGER stop_owner_application"); err != nil {
						return err
					}
					select {
					case observed := <-firstObserved:
						if err := edge.ObservePlanningDelivery(ctx, caller, observed); err != nil {
							return fmt.Errorf("replay independently observed delivery: %w", err)
						}
					case <-ctx.Done():
						return ctx.Err()
					}
				} else if err := broker.DispatchContinuePlanning(ctx, connections.SysengBrokerEngineerWorkflows, caller, edge); err != nil {
					return fmt.Errorf("original delivery: %w", err)
				}
				return broker.DispatchContinuePlanning(ctx, connections.SysengBrokerEngineerWorkflows, caller, edge)
			})
	}()

	for _, expected := range []string{"plan", "refused"} {
		select {
		case connections.SysengEngineerCliWorkflows.Request <- contracts.ContinuePlanning{RequestId: record.RequestId}:
		case err := <-done:
			t.Fatalf("broker stopped before receiving %q: %v", expected, err)
		case <-ctx.Done():
			t.Fatalf("send continuation: %v", ctx.Err())
		}
		select {
		case observed := <-connections.SysengEngineerCliWorkflows.Reply:
			reply, ok := observed.(contracts.PlanningReply)
			if !ok || reply.RequestId != record.RequestId || reply.Outcome != expected {
				t.Fatalf("reply = %+v, want %q on %s", observed, expected, record.RequestId)
			}
			if (reply.ReturnedPlan != nil) != (expected == "plan") {
				t.Fatalf("unexpected plan projection: %+v", reply)
			}
			if failApplication && expected == "plan" {
				firstObserved <- reply
			}
		case err := <-done:
			t.Fatalf("broker stopped before delivering %q: %v", expected, err)
		case <-ctx.Done():
			t.Fatalf("await planning reply %q: %v", expected, ctx.Err())
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestGovernedRetainedPlanningSaveDefaultsOff(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	caller := contracts.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: contracts.CallerRoleEngineer}
	record := brokercontracts.RequestEvidence{
		RequestId: "disabled", CallerId: caller.PrincipalId, ModelRevision: "original",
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
		case stored := <-edge.Records.Commit:
			if stored == nil || !stored.Committed {
				return fmt.Errorf("seed retained Planning record: %+v", stored)
			}
		case <-ctx.Done():
			return ctx.Err()
		}
		reply, err := edge.ContinuePlanning(ctx, caller, contracts.ContinuePlanning{RequestId: record.RequestId})
		if err == nil || err.Error() != "planning continuation is unavailable" || reply.ReturnedPlan != nil {
			return fmt.Errorf("default-off continuation = %+v, %v", reply, err)
		}
		select {
		case edge.Records.Selection <- &brokercontracts.RecordSelection{Caller: caller, RequestId: &record.RequestId}:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case unchanged := <-edge.Records.Records:
			if unchanged == nil || unchanged.Planning == nil || unchanged.Planning.Closed || unchanged.PlanningSaveRead != nil {
				return fmt.Errorf("default-off continuation changed the record: %+v", unchanged)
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
