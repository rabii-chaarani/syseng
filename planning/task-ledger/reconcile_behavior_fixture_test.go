package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const originalBehaviorRed = "Behavior.VC-UC01-01.red"

func installBehaviorTasks(t *testing.T, path string) {
	t.Helper()
	execLedgerFixture(t, path, `INSERT INTO tasks(id,label,work_item,batch,batch_position,serial_order,outcome,model_elements,verification_cases,phase,implementation_task,expected_behavior)
 VALUES ('Fixture.UC01','fixture','Fixture',20,1,20,'check','[]','["VC-UC01-01"]','green',NULL,'check'),
 ('Fixture.UC01.red','fixture','Fixture',21,1,21,'check','[]','["VC-UC01-01"]','red','Fixture.UC01','check');
 INSERT INTO prerequisites VALUES('Fixture.UC01','Fixture.UC01.red',1)`)
}

func writeBehaviorProcedure(t *testing.T, root, procedure string) {
	t.Helper()
	snap, err := capture(root)
	requireSubtaskSuccess(t, err)
	raw := []byte("package fixture")
	requireSubtaskSuccess(t, os.WriteFile(filepath.Join(root, "tests", "case.go"), raw, 0600))
	manifest, err := json.Marshal(map[string]any{
		"model": snap.Model, "nativeReplay": true, "files": map[string]string{"tests/case.go": fingerprint(raw)},
		"verification": []map[string]any{{
			"id": "VC-UC01-01", "model": "Fixture", "owner": []string{"Fixture"}, "path": []string{"tests", "case.go"},
			"procedure": procedure, "requirements": []string{"R-UC01-01"}, "goTestPassed": true}},
	})
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, os.WriteFile(filepath.Join(root, ".opensysml-go.json"), manifest, 0600))
}

func replaceBehaviorProcedure(t *testing.T, path, root string) string {
	t.Helper()
	writeBehaviorProcedure(t, root, "replacement")
	changed := mustManage(t, path, "session").(planReport)
	if len(changed.Suspended) == 0 {
		t.Fatal("unapproved manifest change did not suspend execution")
	}
	successor := adoptPlanRoot(t, path, root).Successors[originalBehaviorRed]
	if !strings.HasPrefix(successor, "Behavior.VC-UC01-01.") || successor == originalBehaviorRed {
		t.Fatal("missing successor")
	}
	return successor
}

func adoptPlanRoot(t *testing.T, path, root string) planReport {
	t.Helper()
	pending := mustManage(t, path, "audit", "--approved-root", root).(planReport)
	return mustManage(t, path, "reconcile", "--approved-root", root, "--expect", pending.Revision).(planReport)
}
