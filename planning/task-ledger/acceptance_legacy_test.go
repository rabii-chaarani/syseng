package main

import (
	"database/sql"
	"encoding/json"
	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
	"os"
	"path/filepath"
	"testing"
)

func legacyDB(t *testing.T) *sql.Tx {
	path := subtaskFixture(t)
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	t.Cleanup(func() { db.Close() })
	tx, err := db.Begin()
	requireSubtaskSuccess(t, err)
	t.Cleanup(func() { tx.Rollback() })
	_, err = applyTaskSubtasks(tx)
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, installPlan(tx, ".", map[string]string{}))
	_, err = tx.Exec(`UPDATE tasks SET detail='{"phase":"red"}' WHERE id='A.implement.red';
 INSERT INTO plan_receipts VALUES('A.implement.red','scope','prior','')`)
	requireSubtaskSuccess(t, err)
	return tx
}
func TestLegacyEquivalence(t *testing.T) {
	tx := legacyDB(t)
	b := acceptance.Brief{Scope: "A.implement", ID: "approved"}
	path := filepath.Join(t.TempDir(), "review.json")
	for _, equivalent := range []bool{false, true} {
		review, _ := json.Marshal(map[string]any{"acceptance_id": b.ID, "red_sha256": "prior", "equivalent": equivalent})
		requireSubtaskSuccess(t, os.WriteFile(path, review, 0600))
		r := request{task: b.Scope, command: "complete", evidence: `{"green":{"required_checks":[{"name":"approved-criteria:approved","evidence":{"sha256":"approved"}}],"review":{"evidence":{"path":"` + filepath.ToSlash(path) + `","sha256":"` + fingerprint(review) + `"}}}}`}
		requireSubtaskSuccess(t, activateAcceptance(tx))
		if equivalentCoverage(tx, &b, r) != equivalent {
			t.Fatal("incorrect coverage", equivalent)
		}
		r.redEvidence = "replacement"
		if equivalentCoverage(tx, &b, r) {
			t.Fatal("replaced a structured Red")
		}
	}
}
