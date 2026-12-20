package main

import (
	"database/sql"
	"encoding/json"
	"testing"
)

func TestMixedPairKeepsHistoryAndRequiresGreenProof(t *testing.T) {
	path := subtaskFixture(t)
	const green = "LocalBroker.wire.engineerRequests"
	const model = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"
	const refs = `["SysengBrokerArchitecture::LocalBroker::engineerRequests","SysengBrokerArchitecture::LocalBroker::engineerWorkflows","SysengOperationGateway::OperationGateway::engineerWork"]`
	execLedgerFixture(t, path, "UPDATE tasks SET id=?,model_elements=? WHERE id='A.implement'", green, refs)
	execLedgerFixture(t, path, "UPDATE tasks SET implementation_task=? WHERE id='A.implement.red'", green)
	execLedgerFixture(t, path, "UPDATE prerequisites SET task_id=? WHERE task_id='A.implement'", green)
	execLedgerFixture(t, path, "UPDATE prerequisites SET prerequisite_id=? WHERE prerequisite_id='A.implement'", green)
	db, err := sql.Open("sqlite", path)
	requireSubtaskSuccess(t, err)
	defer db.Close()
	tx, err := db.Begin()
	requireSubtaskSuccess(t, err)
	defer tx.Rollback()
	s := snapshot{Approved: map[string]string{"revision": model}}
	_, err = applyTaskSubtasks(tx)
	requireSubtaskSuccess(t, err)
	requireSubtaskSuccess(t, installPlan(tx, ".", s.Approved))
	b, err := acceptanceFor(tx, s, green)
	requireSubtaskSuccess(t, err)
	if b.Gap != "" || b.ID == "" {
		t.Fatalf("historical gap blocked Green: %+v", b)
	}
	r := request{command: "complete", task: green, evidence: "{}"}
	if checkAcceptance(b, r) == nil {
		t.Fatal("accepted unrelated artifact")
	}
	evidence, _ := json.Marshal(map[string]any{"green": map[string]any{"acceptance_id": b.ID, "acceptance": map[string]string{"sha256": fingerprint([]byte(b.Artifact))}}})
	r.evidence = string(evidence)
	requireSubtaskSuccess(t, checkAcceptance(b, r))
	var report planReport
	requireSubtaskSuccess(t, auditAcceptance(tx, s, &report))
	if report.HistoricalFindings["A.implement.red"] == "" || report.AcceptanceHolds[green] != "" {
		t.Fatalf("incorrect classification: %+v", report)
	}
	var detail string
	requireSubtaskSuccess(t, tx.QueryRow("SELECT detail FROM tasks WHERE id='A.implement.red' AND state='completed'").Scan(&detail))
	if detail != "preserved evidence" {
		t.Fatal(detail)
	}
}
