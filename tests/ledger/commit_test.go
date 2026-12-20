// Hold a rollback-journal reader open while a separate writer attempts
// a claim. SQLite lets an immediate writer reserve the database, but
// the reader can prevent its final commit. This isolates the failure
// after SQL execution and verifies that success is reported after commit.
// The fixture uses the default journal mode of the current shared file.
// SQLite's configured timeout can delay the failure. After releasing the
// reader, inspect the actual persisted row as part of the assertion.
package ledger_test

import "strings"

func checkBusyCommit(f *fixture) {
	reader, err := f.db.Begin()
	if err != nil {
		f.t.Fatal(err)
	}
	defer reader.Rollback()
	var state string
	if err := reader.QueryRow("SELECT state FROM tasks WHERE id='A.implement'").Scan(&state); err != nil {
		f.t.Fatal(err)
	}
	output, err := fixtureCommand(f, "claim", "A.implement", "--agent", "writer").CombinedOutput()
	if err == nil || !strings.Contains(string(output), "locked") || strings.Contains(string(output), `"agent"`) {
		f.t.Fatalf("busy commit should report a failure without a success result: %v, %s", err, output)
	}
	if err := reader.Rollback(); err != nil {
		f.t.Fatal(err)
	}
	item := decode[map[string]any](f.t, runFixture(f, "show", "A.implement"))
	if item["state"] != state || item["agent"] != nil {
		f.t.Fatalf("failed commit changed the task: %v", item)
	}
}
