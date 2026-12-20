// The original command fixture owns the task and edge definitions. Supply
// valid plan and model identities for the amendment snapshot in this test.
package main

import (
	"os"
	"testing"
)

func subtaskFixtureSQL(t *testing.T) string {
	t.Helper()
	seed, err := os.ReadFile("../../tests/ledger/fixture.sql")
	requireSubtaskSuccess(t, err)
	return string(seed) + `INSERT INTO metadata VALUES
		('model_revision',printf('%064x',1)), ('plan_sha256',printf('%064x',2));`
}

func requireSubtaskSuccess(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
