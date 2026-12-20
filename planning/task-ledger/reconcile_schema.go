package main

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"modernc.org/sqlite"
)

// Older clients do not register this function and must fail before mutating
// any v1 plan table. It is a version fence, not a security boundary.
func init() {
	sqlite.MustRegisterScalarFunction("syseng_plan_v1", 0, func(*sqlite.FunctionContext, []driver.Value) (driver.Value, error) { return int64(1), nil })
}

const planSchema = `
CREATE TABLE plan_config(id INTEGER PRIMARY KEY CHECK(id=1), root TEXT NOT NULL, snapshot TEXT NOT NULL,approved TEXT NOT NULL);
CREATE TABLE plan_nodes(id TEXT PRIMARY KEY REFERENCES tasks(id), parent TEXT NOT NULL REFERENCES tasks(id), kind TEXT NOT NULL, identity TEXT NOT NULL, active INTEGER NOT NULL);
CREATE TABLE plan_edges(consumer TEXT NOT NULL REFERENCES tasks(id), producer TEXT NOT NULL REFERENCES tasks(id), reason TEXT NOT NULL, PRIMARY KEY(consumer,producer));
CREATE TABLE plan_history(seq INTEGER PRIMARY KEY, revision TEXT NOT NULL, changes TEXT NOT NULL, recorded TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE plan_receipts(id TEXT PRIMARY KEY REFERENCES tasks(id), scope TEXT NOT NULL, digest TEXT NOT NULL, prior TEXT NOT NULL);
CREATE VIEW plan_pending AS
 WITH RECURSIVE unresolved(id) AS (
 SELECT id FROM tasks WHERE state!='completed'
 UNION SELECT p.task_id FROM prerequisites p JOIN unresolved u ON p.prerequisite_id=u.id)
 SELECT id FROM unresolved;
DROP VIEW ready_tasks;
CREATE VIEW ready_tasks AS SELECT t.* FROM tasks t WHERE t.state='pending'
 AND NOT EXISTS (SELECT 1 FROM plan_nodes n WHERE n.id=t.id AND (n.active=0 OR n.kind='approval'))
 AND NOT EXISTS (SELECT 1 FROM prerequisites p JOIN plan_pending u ON u.id=p.prerequisite_id WHERE p.task_id=t.id);
`

func installed(tx *sql.Tx) (bool, error) {
	var n int
	err := tx.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='plan_config'").Scan(&n)
	return n == 1, err
}

func installPlan(tx *sql.Tx, root string, approved map[string]string) error {
	if _, err := tx.Exec(planSchema); err != nil {
		return err
	}
	data, err := json.Marshal(approved)
	if err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO plan_config VALUES(1,?,'{}',?)", root, string(data)); err != nil {
		return err
	}
	for _, table := range []string{"tasks", "metadata", "prerequisites", "task_subtasks", "plan_nodes", "plan_edges", "plan_config", "plan_history", "plan_receipts"} {
		for _, op := range []string{"INSERT", "UPDATE", "DELETE"} {
			ddl := fmt.Sprintf("CREATE TRIGGER guard_%s_%s BEFORE %s ON %s BEGIN SELECT syseng_plan_v1(); END", table, op, op, table)
			if _, err := tx.Exec(ddl); err != nil {
				return err
			}
		}
	}
	return nil
}
