package broker_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func configureCandidate(ctx context.Context, g *gateway.OperationGateway, c api.AuthenticatedCaller) error {
	setRevision(g, denseRevision())
	g.PlanningRules = resolvePlanningRules
	_, err := g.ConfigurePlanningRules(ctx, c, bc.ConfigurePlanningRules{Rules: []bc.ConfiguredPlanningRule{{Content: "explicit prerequisites"}}})
	return err
}

func TestLivePlanningCandidateRetry(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	path := filepath.Join(t.TempDir(), "records.sqlite")
	c := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "one", ProjectId: "A"}
	err := broker.WithGovernedRecords(t.Context(), path, func(ctx context.Context, g *gateway.OperationGateway) error {
		if err := configureCandidate(ctx, g, c); err != nil {
			return err
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			return err
		}
		defer db.Close()
		if _, err = db.ExecContext(ctx, `CREATE TRIGGER stop_completion BEFORE UPDATE ON project_records WHEN NEW.record_type='planning' BEGIN SELECT RAISE(ABORT,'cannot save plan'); END`); err != nil {
			return err
		}
		reply, observe, err := g.StartPlanningForDelivery(ctx, c, api.StartPlanning{ModelRevision: "v1", ScenarioSelections: []string{"Task03"}})
		if err != nil || reply.Outcome != "saveBlocker" || len(reply.Details) != 1 || !strings.Contains(reply.Details[0], "cannot save plan") || reply.ReturnedPlan != nil || observe == nil {
			return fmt.Errorf("failed save %+v %v", reply, err)
		}
		if err := observe(ctx, reply); err != nil {
			return err
		}
		id := reply.RequestId
		active, err := readPlanningRecoveryFixture(ctx, g, c, id)
		if err != nil {
			return err
		}
		original := active.PlanningSaveRead.CurrentCheckpoint.Original
		if original.PinnedRevisionKey == nil || *original.PinnedRevisionKey != "immutable" || active.Planning.Closed || active.Planning.Plan == nil || len(active.Planning.Plan.Tasks) != 4 {
			return fmt.Errorf("lost candidate or pin %+v", original)
		}
		if _, err = db.ExecContext(ctx, `DROP TRIGGER stop_completion; CREATE TABLE writes(payload BLOB); CREATE TRIGGER count_plans AFTER UPDATE ON project_records WHEN NEW.record_type='planning' BEGIN INSERT INTO writes VALUES (NEW.payload); END`); err != nil {
			return err
		}
		g.PlanningRevision = nil
		g.PlanningRules = nil
		if _, err := g.ConfigurePlanningRules(ctx, c, bc.ConfigurePlanningRules{}); err != nil {
			return err
		}
		retry := api.ContinuePlanning{RequestId: id}
		saved, observe, err := g.ContinuePlanningForDelivery(ctx, c, retry)
		wire, wireErr := json.Marshal(saved.ReturnedPlan)
		stored, storedErr := json.Marshal(active.Planning.Plan)
		if err != nil || saved.Outcome != "plan" || saved.RequestId != id || wireErr != nil || storedErr != nil || !bytes.Equal(wire, stored) || observe == nil {
			return fmt.Errorf("retry %+v %v got %s want %s", saved, err, wire, stored)
		}
		current, err := readPlanningRecoveryFixture(ctx, g, c, id)
		if err != nil {
			return err
		}
		expected := *active.Planning
		expected.Closed = true
		if !reflect.DeepEqual(current.Planning, &expected) {
			return fmt.Errorf("stored record changed %+v", current.Planning)
		}
		if err := observe(ctx, saved); err != nil {
			return err
		}
		refused, err := g.ContinuePlanning(ctx, c, retry)
		if err != nil || refused.Outcome != "refused" || refused.ReturnedPlan != nil {
			return fmt.Errorf("closed retry %+v %v", refused, err)
		}
		var count int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM writes").Scan(&count); err != nil || count != 1 {
			return fmt.Errorf("completed saves %d %v", count, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
