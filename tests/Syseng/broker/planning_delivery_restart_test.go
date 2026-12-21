package broker_test

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestLivePlanningLateReceipt(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	for _, role := range []api.CallerRole{api.CallerRoleEngineer, api.CallerRoleAgent} {
		t.Run(string(role), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "records.sqlite")
			c := api.AuthenticatedCaller{ProjectId: "project", PrincipalId: "owner", Role: role}
			var received api.PlanningReply
			var before []byte
			err := broker.WithGovernedRecords(t.Context(), path, func(ctx context.Context, g *gateway.OperationGateway) error {
				engineer := c
				engineer.Role = api.CallerRoleEngineer
				if err := configureCandidate(ctx, g, engineer); err != nil {
					return err
				}
				db, err := sql.Open("sqlite", path)
				if err != nil {
					return err
				}
				defer db.Close()
				if _, err = db.ExecContext(ctx, `CREATE TABLE writes(payload BLOB); CREATE TRIGGER count_plans AFTER UPDATE ON project_records WHEN NEW.record_type='planning' BEGIN INSERT INTO writes VALUES (NEW.payload); END`); err != nil {
					return err
				}
				received, _, err = g.StartPlanningForDelivery(ctx, c, api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task03"}})
				if err != nil || received.Outcome != "plan" || received.ReturnedPlan == nil {
					return fmt.Errorf("start %+v %v", received, err)
				}
				return db.QueryRowContext(ctx, "SELECT payload FROM writes").Scan(&before)
			})
			if err != nil {
				t.Fatal(err)
			}
			err = broker.WithGovernedRecords(t.Context(), path, func(ctx context.Context, g *gateway.OperationGateway) error {
				retry := api.ContinuePlanning{RequestId: received.RequestId}
				if reply, err := g.ContinuePlanning(ctx, c, retry); err == nil || reply.ReturnedPlan != nil {
					return fmt.Errorf("lost reply escaped %+v", reply)
				}
				foreign := c
				foreign.PrincipalId = "other"
				if err := g.ReconcilePlanningReceipt(ctx, foreign, received); err == nil {
					return fmt.Errorf("foreign receipt accepted")
				}
				changed := received
				changed.ReturnedPlan = nil
				if err := g.ReconcilePlanningReceipt(ctx, c, changed); err == nil {
					return fmt.Errorf("incomplete receipt accepted")
				}
				if err := g.ReconcilePlanningReceipt(ctx, c, received); err != nil {
					return err
				}
				if reply, err := g.ContinuePlanning(ctx, c, retry); err != nil || reply.Outcome != "refused" || reply.ReturnedPlan != nil {
					return fmt.Errorf("closed reply %+v, %v", reply, err)
				}
				db, err := sql.Open("sqlite", path)
				if err != nil {
					return err
				}
				defer db.Close()
				var count, publication, applied int
				var after []byte
				if err = db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM writes),(SELECT count(*) FROM project_records WHERE record_type='planning-save-publication'),(SELECT count(*) FROM project_records WHERE record_type='planning-save-application'),payload FROM project_records WHERE record_type='planning'`).Scan(&count, &publication, &applied, &after); err != nil {
					return err
				}
				if count != 1 || publication != 1 || applied != 1 || !bytes.Equal(before, after) {
					return fmt.Errorf("writes %d publication %d application %d", count, publication, applied)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
