package nativequalification

import (
	"database/sql"
	"testing"
)

// seedQualificationRows pins the UC02 descriptors and establishes the exact
// original three-edge prerequisites for both supported native targets.
func seedQualificationRows(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("INSERT INTO metadata VALUES('model_revision',?)", testModelRevision); err != nil {
		t.Fatal(err)
	}
	// The source and both targets remain separate records for the adapter to reconcile.
	// Every evidence record must report this same pinned model revision.
	seedCoreTasks(t, db)
	// Include other UC02 cases to ensure selection uses the approved subset.
	// The pinned list includes each required ID once.
	cases, tests := pinnedUC02Records(t)
	seedTask(t, db, "Planning.UC02.red", "Red test for Planning.UC02", "Planning", 5, 21, 11,
		"Write and run focused tests.", mustJSON(t, []string{"UC02Model"}), cases, tests,
		"completed", "worker", "red evidence", "red")
	seedPlatformTasks(t, db)
	// The graph is seeded before Install so the adapter must copy existing edges.
	seedPlatformPrerequisites(t, db)
}

// seedCoreTasks adds the shared assembly and completed per-platform prerequisites.
func seedCoreTasks(t *testing.T, db *sql.DB) {
	seedTask(t, db, "Syseng.assemble", "Assemble syseng", "Syseng", 12, 10, 6, "assemble", "[]", "[]", "[]", "pending", "", "", "green")
	seedTask(t, db, "MacOSAppleSilicon.ipc", "Implement macOS IPC", "MacOSAppleSilicon", 12, 11, 7, "ipc", "[]", "[]", "[]", "completed", "worker", "done", "green")
	seedTask(t, db, "MacOSAppleSilicon.worker", "Implement macOS worker", "MacOSAppleSilicon", 12, 12, 8, "worker", "[]", "[]", "[]", "completed", "worker", "done", "green")
	seedTask(t, db, "WindowsX64.ipc", "Implement Windows IPC", "WindowsX64", 12, 13, 9, "ipc", "[]", "[]", "[]", "completed", "worker", "done", "green")
	seedTask(t, db, "WindowsX64.worker", "Implement Windows worker", "WindowsX64", 12, 14, 10, "worker", "[]", "[]", "[]", "completed", "worker", "done", "green")
}

// pinnedUC02Records supplies unrelated cases plus full records for every required case.
func pinnedUC02Records(t *testing.T) (string, string) {
	t.Helper()
	// An unrelated case proves selection uses the approved subset.
	// Paths and verifies prove the selected records retain non-identity fields.
	cases := []string{"VC-UC02-01", CaseIDs[0], CaseIDs[1], "VC-UC02-13", CaseIDs[2]}
	descriptors := []map[string]any{
		{"id": "VC-UC02-01", "useCase": "UC02", "verifies": []string{"R-UC02-01"}},
		{"id": CaseIDs[0], "useCase": "UC02", "path": "save-before-return.go", "verifies": []string{"R-UC02-10"}},
		{"id": CaseIDs[1], "useCase": "UC02", "path": "close-on-return.go", "verifies": []string{"R-UC02-11"}},
		{"id": "VC-UC02-13", "useCase": "UC02", "verifies": []string{"R-UC02-01"}},
		{"id": CaseIDs[2], "useCase": "UC02", "path": "retry-save.go", "verifies": []string{"R-UC02-10", "R-UC02-11"}},
	}
	return mustJSON(t, cases), mustJSON(t, descriptors)
}

// seedPlatformTasks creates pending full verification rows with their original
// model references and outcome text for byte-for-byte preservation assertions.
func seedPlatformTasks(t *testing.T, db *sql.DB) {
	// Both rows share a batch so new positions must be appended distinctly.
	seedTask(t, db, "MacOSAppleSilicon.verify", "Verify native assembly", "MacOSAppleSilicon", 12, 1, 12,
		"Assemble and fingerprint this native build.", mustJSON(t, []string{"MacModel"}), "[]", "[]",
		"pending", "", "", "verification")
	seedTask(t, db, "WindowsX64.verify", "Verify native assembly", "WindowsX64", 12, 2, 13,
		"Assemble and fingerprint this native build.", mustJSON(t, []string{"WindowsModel"}), "[]", "[]",
		"pending", "", "", "verification")
}

// seedPlatformPrerequisites preserves the platform-specific modeled order.
func seedPlatformPrerequisites(t *testing.T, db *sql.DB) {
	// Windows begins with shared assembly; macOS begins with its protected IPC and worker.
	seedEdge(t, db, "MacOSAppleSilicon.verify", "MacOSAppleSilicon.ipc", 1)
	seedEdge(t, db, "MacOSAppleSilicon.verify", "MacOSAppleSilicon.worker", 2)
	seedEdge(t, db, "MacOSAppleSilicon.verify", "Syseng.assemble", 3)
	seedEdge(t, db, "WindowsX64.verify", "Syseng.assemble", 1)
	seedEdge(t, db, "WindowsX64.verify", "WindowsX64.ipc", 2)
	seedEdge(t, db, "WindowsX64.verify", "WindowsX64.worker", 3)
}
