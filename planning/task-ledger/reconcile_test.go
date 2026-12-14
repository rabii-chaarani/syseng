package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func managedCommand(db string, args ...string) (any, error) {
	r, err := parseArgs(append([]string{"--db", db}, args...))
	if err != nil {
		return nil, err
	}
	return transact(r)
}

func testPlanRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"model", "src", "tests", "planning/internal", "planning/tdd-plan", "planning/task-ledger"} {
		requireSubtaskSuccess(t, os.MkdirAll(filepath.Join(root, dir), 0700))
	}
	for name, text := range map[string]string{"model/entry.sysml": "package Test;", "go.mod": "module test", "go.sum": "", ".opensysml-go.json": `{"model":"a67b262db77696816f02d201a3c8e1ecda8071a03392f567145e5607bb805f66","verification":[],"traces":[],"actionBindings":[]}`} {
		requireSubtaskSuccess(t, os.WriteFile(filepath.Join(root, name), []byte(text), 0600))
	}
	return root
}

func preview(t *testing.T, path, root string) planReport {
	t.Helper()
	result, err := managedCommand(path, "audit", "--root", root)
	requireSubtaskSuccess(t, err)
	return result.(planReport)
}

func setTestApproval(t *testing.T, path, root string) {
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	s, err := capture(root)
	requireSubtaskSuccess(t, err)
	_, err = db.Exec("UPDATE metadata SET value=? WHERE name='model_revision'", s.Model)
	requireSubtaskSuccess(t, err)
}
func migrate(t *testing.T, path, root string) planReport {
	t.Helper()
	setTestApproval(t, path, root)
	initial := preview(t, path, root)
	result, err := managedCommand(path, "reconcile", "--root", root, "--expect", initial.Revision)
	requireSubtaskSuccess(t, err)
	if hashValue(initial) != hashValue(result) {
		t.Fatal("migration differed from preview")
	}
	return result.(planReport)
}

func TestResolutionSurvivesReleaseAndPreservesOwner(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	_, err = db.Exec("UPDATE tasks SET state='blocked',agent='owner',detail='Missing verified admission' WHERE id='Other.red'")
	requireSubtaskSuccess(t, err)
	migrate(t, path, root)
	_, err = managedCommand(path, "release", "Other.red", "--agent", "owner")
	requireSubtaskSuccess(t, err)
	if _, err = managedCommand(path, "claim", "Other.red", "--agent", "owner"); err == nil || !strings.Contains(err.Error(), "Resolve.") {
		t.Fatalf("release bypass: %v", err)
	}
	show, err := managedCommand(path, "show", "Other.red")
	requireSubtaskSuccess(t, err)
	pending := show.(taskDetailWithSubtasksView).Waiting
	if len(pending) != 1 {
		t.Fatal(pending)
	}
	if _, err = managedCommand(path, "claim", pending[0], "--agent", "resolver"); err != nil {
		t.Fatal(err)
	}
	if _, err = managedCommand(path, "complete", pending[0], "--agent", "resolver", "--evidence", "pass"); err == nil {
		t.Fatal("accepted unstructured evidence")
	}
	s, err := capture(root)
	requireSubtaskSuccess(t, err)
	file := filepath.Join(t.TempDir(), "observation")
	rv, err := managedCommand(path, "show", pending[0])
	requireSubtaskSuccess(t, err)
	observation, err := json.Marshal(map[string]string{"target": pending[0], "criterion": fingerprint([]byte(rv.(taskDetailWithSubtasksView).Outcome)), "source": hashValue(s.Files), "model": s.Model, "observed": "verified admission", "boundary": "actual observation", "result": "pass"})
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, os.WriteFile(file, observation, 0600))
	proof := map[string]any{
		"schema_version": 1, "phase": "resolution", "scope": map[string]string{"kind": "task", "id": pending[0]},
		"source":     map[string]string{"revision": hashValue(s.Files), "tree_sha256": hashValue(s.Files)},
		"model":      map[string]any{"revision": strings.Repeat("b", 40), "sha256": s.Model, "approved": true},
		"resolution": map[string]any{"target": pending[0], "method": "actual observation", "result": "pass", "claim": "verified admission", "evidence": map[string]string{"path": file, "sha256": fingerprint(observation)}}}
	raw, err := json.Marshal(proof)
	requireSubtaskSuccess(t, err)
	_, err = managedCommand(path, "complete", pending[0], "--agent", "resolver", "--evidence", string(raw))
	requireSubtaskSuccess(t, err)
	_, err = managedCommand(path, "claim", "Other.red", "--agent", "owner")
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, os.WriteFile(file, []byte("wrong"), 0600))
	if _, err = managedCommand(path, "resume", "Other.red", "--agent", "owner"); err == nil {
		t.Fatal("stale evidence accepted")
	}
	shown, err := managedCommand(path, "show", "Other.red")
	requireSubtaskSuccess(t, err)
	view := shown.(taskDetailWithSubtasksView)
	if !view.Suspended || view.Agent == nil || *view.Agent != "owner" {
		t.Fatalf("claim was lost: %+v", view)
	}
}

func TestRollbackAndStalePreview(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	first := preview(t, path, root)
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	var count int
	check := func() {
		requireSubtaskSuccess(t, db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name IN ('plan_config','task_subtasks')").Scan(&count))
		if count != 0 {
			t.Fatal("partial migration")
		}
	}
	check()
	requireSubtaskSuccess(t, os.WriteFile(filepath.Join(root, "src", "changed.go"), []byte("package changed"), 0600))
	if _, err = managedCommand(path, "reconcile", "--root", root, "--expect", first.Revision); err == nil {
		t.Fatal("accepted stale preview")
	}
	check()
	second := preview(t, path, root)
	_, err = managedCommand(path, "claim", "Other.red", "--agent", "worker")
	requireSubtaskSuccess(t, err)
	if _, err = managedCommand(path, "reconcile", "--root", root, "--expect", second.Revision); err == nil {
		t.Fatal("ignored intervening claim")
	}
	check()
	_, err = db.Exec("INSERT INTO prerequisites VALUES('A.implement.red','B.consumer',1)")
	requireSubtaskSuccess(t, err)
	if _, err = managedCommand(path, "audit", "--root", root); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("cycle accepted: %v", err)
	}
	check()
}

func TestSessionConverges(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	migrate(t, path, root)
	before := preview(t, path, root)
	if len(before.Added)+len(before.Edges)+len(before.Removed)+before.Missing != 0 {
		t.Fatalf("non-idempotent %+v", before)
	}
	_, err := managedCommand(path, "session")
	requireSubtaskSuccess(t, err)
	if after := preview(t, path, root); after.Revision != before.Revision {
		t.Fatal("session wrote duplicate history")
	}
}

func TestLateFailureRollsBackMigration(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	_, err = db.Exec(`CREATE TRIGGER stop_migration BEFORE INSERT ON tasks WHEN new.id LIKE 'Resolve.%'
 BEGIN SELECT raise(abort,'injected after schema'); END`)
	requireSubtaskSuccess(t, err)
	if _, err = managedCommand(path, "audit", "--root", root); err == nil || !strings.Contains(err.Error(), "injected after schema") {
		t.Fatalf("expected controlled failure: %v", err)
	}
	var count int
	requireSubtaskSuccess(t, db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name IN ('plan_config','task_subtasks','plan_history')").Scan(&count))
	if count != 0 {
		t.Fatal("failed preview leaked schema or partial work")
	}
}

func TestMissingProofCannotCompleteOrResume(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	_, err = db.Exec("UPDATE tasks SET state='claimed',agent='owner' WHERE id='B.consumer'")
	requireSubtaskSuccess(t, err)
	result := migrate(t, path, root)
	if len(result.Suspended) != 1 || result.Suspended[0] != "B.consumer" {
		t.Fatal(result.Suspended)
	}
	if _, err = managedCommand(path, "complete", "B.consumer", "--agent", "owner", "--evidence", "any"); err == nil || !strings.Contains(err.Error(), "A.implement") {
		t.Fatalf("blocked completion: %v", err)
	}
	if _, err = managedCommand(path, "resume", "B.consumer", "--agent", "owner"); err == nil {
		t.Fatal("resumed before prerequisite")
	}
	// Simulate the separately verified prerequisite transition inside a transaction.
	tx, err := db.Begin()
	requireSubtaskSuccess(t, err)
	_, err = tx.Exec("UPDATE tasks SET state='completed',detail='historical evidence',agent='prior' WHERE id='A.implement'")
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, tx.Commit())
	if _, err = managedCommand(path, "resume", "B.consumer", "--agent", "other"); err == nil {
		t.Fatal("resumed by wrong owner")
	}
	_, err = managedCommand(path, "resume", "B.consumer", "--agent", "owner")
	requireSubtaskSuccess(t, err)
}
