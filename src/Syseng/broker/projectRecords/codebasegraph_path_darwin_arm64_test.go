package projectRecords

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"testing"
)

const testPilotRoot = "/private/var/db/syseng-codebasegraph-needs"
const testDiagnosticRoot = "/private/var/db/syseng-native-test-407"

func pilotTestPaths(root string) installation {
	var s installation
	s.Caller.ProjectId = "codebaseGraph"
	s.State.Base = bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: s.Caller.ProjectId, SnapshotId: "9321292cea1465f13df0dedb8ce00f8c04e05b57"}, ModelEntry: "model/system_model.sysml"}
	s.Records = root + "/records/state.sqlite"
	s.Journal = root + "/journal/state.sqlite"
	s.Control = root + "/activation/state.sqlite"
	return s
}

func TestNoDesktopPilotStores(t *testing.T) {
	for _, uid := range []int{0, 462, 501} {
		for _, root := range []string{testPilotRoot, "/var/db/syseng-codebasegraph-needs", testPilotRoot + "/../syseng-codebasegraph-needs"} {
			if allowedStorePaths(uid, pilotTestPaths(root)) {
				t.Errorf("pilot path allowed to UID %d via %s", uid, root)
			}
		}
	}
}

func TestN1RecheckPreparedOverlay(t *testing.T) {
	s, a, w, o := draftFixture(t)
	prepared, err := w.Prepare(t.Context(), a, o, designCheck())
	if err != nil {
		t.Fatal(err)
	}
	prepared.Observation.Commit.Source.Overlay[0].Contents += " changed after preparation"
	if w.Commit(t.Context(), a, prepared, designCheck()) == nil {
		t.Fatal("committed bytes other than the authorized candidate")
	}
	tx, err := s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if !firstSame(t.Context(), tx, a.Caller.ProjectId, "design-version", o.Commit.ExpectedDesignVersion) {
		t.Fatal("changed design on denial")
	}
}

func TestNoGenericPilotOpen(t *testing.T) {
	for _, name := range []string{testPilotRoot + "/records/state.sqlite", "/var/db/syseng-codebasegraph-needs/journal/state.sqlite", "/System/Volumes/Data" + testPilotRoot + "/records/state.sqlite", "file:" + testPilotRoot + "/activation/state.sqlite?mode=rw", "file:///private/var/db/syseng-codebasegraph%2Dneeds/records/state.sqlite", "/private/var/db/SYSENG-codebasegraph-needs/records/state.sqlite"} {
		if _, err := policySQLiteURL(name); err == nil {
			t.Errorf("ordinary pool can address pilot data via %q", name)
		}
	}
	if _, err := policySQLiteURL(testPilotRoot + "-other/state.sqlite"); err != nil {
		t.Fatal("unrelated project blocked", err)
	}
	if !codebaseGraphBuild && (allowedStorePaths(461, pilotTestPaths(testPilotRoot)) || !allowedStorePaths(461, pilotTestPaths(testDiagnosticRoot))) {
		t.Fatal("default registration changed")
	}
}
