package main

import (
	"encoding/json"
	"testing"
)

func TestTypedWireWithoutCase(t *testing.T) {
	t.Setenv("SYSENG_ACCEPTANCE", "1")
	const pin = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"
	const scope = "LocalBroker.wire.engineerRequests"
	task := map[string]any{"group": "LocalBroker", "label": scope, "model": []string{"SysengBrokerArchitecture::LocalBroker::engineerRequests", "SysengBrokerArchitecture::LocalBroker::engineerWorkflows", "SysengOperationGateway::OperationGateway::engineerWork"}, "outcome": "Exercise both endpoints", "prerequisites": []string{}}
	plan, _ := json.Marshal(map[string]any{"modelRevision": pin, "tasks": map[string]any{scope: task}})
	scaffold, _ := json.Marshal(scaffoldFixture(pin, []map[string]any{}))
	rows, err := withRedGreen(plan, scaffold, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = toDiscoveryTasks(rows); err != nil {
		t.Fatal(err)
	}
	if id, err := taskText(rows[scope], "acceptanceId"); err != nil || id == "" {
		t.Fatal("missing typed exchange", err)
	}
}
