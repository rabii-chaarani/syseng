package main

import (
	"database/sql"
	"testing"
)

func nativeScopeFixture(t *testing.T) (*sql.Tx, snapshot) {
	t.Helper()
	path := subtaskFixture(t)
	const scope = "DesktopDeployment.UC01.VM.P5"
	const record = `{"approved_breakdown_sha256":"4104b676880f37bb132f4e2d95a9df1e5de0759d428692a213edd605fda0001c","decision_sha256":"3c1a6c455fdc5d110437b0cee3ebb02e1842869bcaf341eb0291fdc9b79e7c51","model_revision":"7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd","plan_sha256":"1624095a43f86073e2fe49505bbe95e500faee362cefc377f3408422b53d0057","scope_sha256":"4104b676880f37bb132f4e2d95a9df1e5de0759d428692a213edd605fda0001c","source_revision":"3b4caf34eecaf953b119411e6af5ebcc5b7cd764","source_tree":"40d140d61e780fbaaef5e71abfccaf0c05f43274"}`
	const behavior = `Verify independent freshness and exclusive writer rights. Fence actual writer entry, persist uncertainty before effects and reconcile by original key after crashes. Never repeat an uncertain write. Deny stale or unavailable authority.`
	execLedgerFixture(t, path, `UPDATE metadata SET value=? WHERE name='plan_sha256'`, "1624095a43f86073e2fe49505bbe95e500faee362cefc377f3408422b53d0057")
	execLedgerFixture(t, path, `UPDATE metadata SET value=? WHERE name='model_revision'`, "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b")
	execLedgerFixture(t, path, `INSERT INTO metadata VALUES ('amendment.DesktopDeployment.UC01.NativeMac.R1',?)`, "de8fad92d3ffe893838ca3e95e594c613693845b36c36e3b51585c3bfcfb7cd4:2a5ac59f4475ab6d12a0074501d0e517d298759418bc6a623550038e53df695e")
	for i, id := range []string{scope, scope + ".red"} {
		phase := "green"
		var parent any
		if i == 1 {
			phase = "red"
			parent = scope
		}
		execLedgerFixture(t, path, "INSERT INTO metadata VALUES (?,?)", "amendment."+id+".R2", record)
		execLedgerFixture(t, path, `INSERT INTO tasks(id,label,work_item,batch,batch_position,serial_order,outcome,expected_behavior,model_elements,verification_cases,phase,implementation_task,verification_tests)
 VALUES (?,?,'DesktopDeployment',?,1,?,?,?,'["MacOSManagedFirstNeeds"]','[]',?,?,'[]')`, id, id, 196+i, 387+i, behavior, behavior, phase, parent)
	}
	execLedgerFixture(t, path, "INSERT INTO prerequisites VALUES (?,?,1)", scope, scope+".red")
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	t.Cleanup(func() { db.Close() })
	tx, err := db.Begin()
	requireSubtaskSuccess(t, err)
	t.Cleanup(func() { tx.Rollback() })
	snap := snapshot{Approved: map[string]string{"revision": "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"}}
	_, err = applyTaskSubtasks(tx)
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, installPlan(tx, ".", snap.Approved))
	return tx, snap
}

func TestNativeScopeLedger(t *testing.T) {
	tx, s := nativeScopeFixture(t)
	const scope = "DesktopDeployment.UC01.VM.P5"
	red, err := acceptanceFor(tx, s, scope+".red")
	requireSubtaskSuccess(t, err)
	green, err := acceptanceFor(tx, s, scope)
	requireSubtaskSuccess(t, err)
	if red.Gap != "" || red.ID == "" || red.ID != green.ID || red.Model != "7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd" || len(red.Criteria) != 5 {
		t.Fatalf("missing approved native pair: %s", red.Gap)
	}
	_, err = tx.Exec("DELETE FROM metadata WHERE name=?", "amendment."+scope+".R2")
	requireSubtaskSuccess(t, err)
	held, err := acceptanceFor(tx, s, scope+".red")
	requireSubtaskSuccess(t, err)
	if held.Gap == "" {
		t.Fatal("missing partner approval admitted")
	}
}
