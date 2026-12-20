package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestRollbackAndStalePreview(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	first := preview(t, path, root)
	checkSchemaAbsent(t, path)
	requireSubtaskSuccess(t, os.WriteFile(filepath.Join(root, "src", "changed.go"), []byte("package changed"), 0600))
	mustReject(t, path, "", "reconcile", "--root", root, "--expect", first.Revision)
	checkSchemaAbsent(t, path)

	second := preview(t, path, root)
	mustManage(t, path, "claim", "Other.red", "--agent", "worker")
	mustReject(t, path, "", "reconcile", "--root", root, "--expect", second.Revision)
	checkSchemaAbsent(t, path)

	execLedgerFixture(t, path, "INSERT INTO prerequisites VALUES('A.implement.red','B.consumer',1)")
	mustReject(t, path, "cycle", "audit", "--root", root)
	checkSchemaAbsent(t, path)
}

func TestLateFailureRollsBackMigration(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	execLedgerFixture(t, path, `CREATE TRIGGER stop_migration BEFORE INSERT ON tasks WHEN new.id LIKE 'Resolve.%'
 BEGIN SELECT raise(abort,'injected after schema'); END`)
	mustReject(t, path, "injected after schema", "audit", "--root", root)
	checkSchemaAbsent(t, path)
}

func checkSchemaAbsent(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	var count int
	requireSubtaskSuccess(t, db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name IN ('plan_config','task_subtasks','plan_history')").Scan(&count))
	if count != 0 {
		t.Fatal("failed preview leaked schema or partial work")
	}
}
