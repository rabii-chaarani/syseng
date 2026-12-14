package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChangedBehaviourRetainsOwnerAndRewiresConsumer(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	_, err = db.Exec(`INSERT INTO tasks(id,label,work_item,batch,batch_position,serial_order,outcome,model_elements,verification_cases,phase,implementation_task,expected_behavior)
 VALUES ('Fixture.UC01','fixture','Fixture',20,1,20,'check','[]','["VC-UC01-01"]','green',NULL,'check'),
 ('Fixture.UC01.red','fixture','Fixture',21,1,21,'check','[]','["VC-UC01-01"]','red','Fixture.UC01','check');
 INSERT INTO prerequisites VALUES('Fixture.UC01','Fixture.UC01.red',1)`)
	requireSubtaskSuccess(t, err)
	change := func(procedure string) {
		snap, err := capture(root)
		requireSubtaskSuccess(t, err)
		raw := []byte("package fixture")
		requireSubtaskSuccess(t, os.WriteFile(filepath.Join(root, "tests", "case.go"), raw, 0600))
		manifest, err := json.Marshal(map[string]any{"model": snap.Model, "nativeReplay": true, "files": map[string]string{"tests/case.go": fingerprint(raw)}, "verification": []map[string]any{{
			"id": "VC-UC01-01", "model": "Fixture", "owner": []string{"Fixture"}, "path": []string{"tests", "case.go"}, "procedure": procedure, "requirements": []string{"R-UC01-01"}, "goTestPassed": true}}})
		requireSubtaskSuccess(t, err)
		requireSubtaskSuccess(t, os.WriteFile(filepath.Join(root, ".opensysml-go.json"), manifest, 0600))
	}
	change("original")
	migrate(t, path, root)
	const original = "Behavior.VC-UC01-01.red"
	_, err = managedCommand(path, "claim", original, "--agent", "worker")
	requireSubtaskSuccess(t, err)
	change("replacement")
	changed, err := managedCommand(path, "session")
	requireSubtaskSuccess(t, err)
	if len(changed.(planReport).Suspended) == 0 {
		t.Fatal("unapproved manifest change did not suspend execution")
	}
	preview, err := managedCommand(path, "audit", "--approved-root", root)
	requireSubtaskSuccess(t, err)
	v, err := managedCommand(path, "reconcile", "--approved-root", root, "--expect", preview.(planReport).Revision)
	requireSubtaskSuccess(t, err)
	successor := v.(planReport).Successors[original]
	if !strings.HasPrefix(successor, "Behavior.VC-UC01-01.") || successor == original {
		t.Fatal("missing successor")
	}
	detail, err := managedCommand(path, "show", successor)
	requireSubtaskSuccess(t, err)
	view := detail.(taskDetailWithSubtasksView)
	if view.Agent == nil || *view.Agent != "worker" || view.Suspended {
		t.Fatalf("lost owner after new manifest adoption %v", view)
	}
	if _, err = managedCommand(path, "resume", original, "--agent", "worker"); err == nil {
		t.Fatal("superseded task resumed")
	}

	change("original")
	rollback, err := managedCommand(path, "audit", "--approved-root", root)
	requireSubtaskSuccess(t, err)
	_, err = managedCommand(path, "reconcile", "--approved-root", root, "--expect", rollback.(planReport).Revision)
	requireSubtaskSuccess(t, err)
	_, err = managedCommand(path, "resume", original, "--agent", "worker")
	requireSubtaskSuccess(t, err)
}
