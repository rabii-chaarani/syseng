package nativequalification

import (
	"database/sql"
	"testing"
)

// seedTask supplies one fixture row and keeps lifecycle nulls compatible with
// the same state constraint used by the production ledger.
func seedTask(t *testing.T, db *sql.DB, id, label, item string, batch, position, serial int, outcome, elements, cases, tests, state, agent, detail, phase string) {
	t.Helper()
	var agentValue, detailValue any
	// Empty owner/detail values become SQL NULL under the persisted state invariant.
	// Empty strings must become SQL NULL for the pending/completed state check.
	if agent != "" {
		agentValue = agent
	}
	if detail != "" {
		detailValue = detail
	}
	_, err := db.Exec("INSERT INTO tasks(id,label,work_item,batch,batch_position,serial_order,outcome,"+
		"model_elements,verification_cases,verification_tests,state,agent,detail,phase) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
		id, label, item, batch, position, serial, outcome, elements, cases, tests, state, agentValue, detailValue, phase)
	if err != nil {
		t.Fatalf("seed %s: %v", id, err)
	}
}

// seedEdge gives every original platform dependency its exact historical position.
func seedEdge(t *testing.T, db *sql.DB, task, prerequisiteID string, position int) {
	t.Helper()
	if _, err := db.Exec("INSERT INTO prerequisites VALUES(?,?,?)", task, prerequisiteID, position); err != nil {
		t.Fatalf("seed prerequisite %s -> %s: %v", task, prerequisiteID, err)
	}
}
