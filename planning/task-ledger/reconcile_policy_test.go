package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnapprovedInputSuspendsActiveClaim(t *testing.T) {
	root, path := testPlanRoot(t), subtaskFixture(t)
	setTestApproval(t, path, root)
	_, err := managedCommand(path, "claim", "Other.red", "--agent", "owner")
	requireSubtaskSuccess(t, err)
	migrate(t, path, root)
	input := filepath.Join(root, "model/entry.sysml")
	requireSubtaskSuccess(t, os.WriteFile(input, []byte("package Changed;"), 0600))
	if _, err = managedCommand(path, "resume", "Other.red", "--agent", "owner"); err == nil {
		t.Fatal("resumed with unapproved source")
	}
	result, err := managedCommand(path, "session")
	requireSubtaskSuccess(t, err)
	report := result.(planReport)
	if len(report.Suspended) != 1 || report.Suspended[0] != "Other.red" {
		t.Fatal(report.Suspended)
	}
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	var available int
	requireSubtaskSuccess(t, db.QueryRow("SELECT count(*) FROM ready_tasks JOIN plan_nodes USING(id) WHERE kind='approval'").Scan(&available))
	if available != 0 {
		t.Fatal("the automatic guard is claimable")
	}
	requireSubtaskSuccess(t, os.WriteFile(input, []byte("package Test;"), 0600))
	_, err = managedCommand(path, "resume", "Other.red", "--agent", "owner")
	requireSubtaskSuccess(t, err)
}

func TestAdmissionCannotUseDenial(t *testing.T) {
	var task taskView
	task.ID = "Resolve.admission"
	task.Outcome = "Prove authenticated positive draft admission"
	var proof proofHeader
	proof.Model.SHA256 = strings.Repeat("a", 64)
	proof.Source.Revision = strings.Repeat("b", 40)
	proof.Resolution.Method = "native"
	proof.Resolution.Target = task.ID
	proof.Resolution.Evidence.Path = filepath.Join(t.TempDir(), "observation")
	for _, admitted := range []bool{false, true} {
		data, err := json.Marshal(map[string]any{
			"target": task.ID, "criterion": fingerprint([]byte(task.Outcome)), "model": proof.Model.SHA256, "source": proof.Source.Revision,
			"boundary": "native", "result": "pass", "observed": "admission observation", "admitted": admitted, "writer_ready": true, "scenario_absent": true})
		requireSubtaskSuccess(t, err)
		requireSubtaskSuccess(t, os.WriteFile(proof.Resolution.Evidence.Path, data, 0600))
		proof.Resolution.Evidence.SHA256 = fingerprint(data)
		if err = resolutionObservation(task, proof); (err == nil) != admitted {
			t.Fatalf("admission %v: %v", admitted, err)
		}
	}
}

func TestQualifiedScopeTracksSourceAndTestEdits(t *testing.T) {
	const owner = "Syseng.broker.codeEvidence"
	s := snapshot{Files: map[string]string{"src/Syseng/broker/codeEvidence/owner.go": "base", "tests/Syseng/broker/codeEvidence/exercise.go": "base"}}
	for path := range s.Files {
		before := scopeHash(s, owner)
		s.Files[path] = "updated"
		if before == scopeHash(s, owner) {
			t.Errorf("lost scoped change in %s", path)
		}
	}
	if canonicalComponent(owner) != "CodeEvidence" {
		t.Fatal("wrong delivery component")
	}
}
