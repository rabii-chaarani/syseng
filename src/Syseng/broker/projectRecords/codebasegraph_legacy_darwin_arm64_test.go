//go:build darwin && arm64 && syseng_codebasegraph

package projectRecords

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"testing"
)

func TestLegacyStoreRejectsUnsignedLocation(t *testing.T) {
	// The legacy first-use API has no current consent, even for the correct broker.
	if allowedStorePaths(461, pilotTestPaths(testPilotRoot)) {
		t.Fatal("plain installation paths alone permit legacy provisioning and reopen")
	}
}
func TestNoOrdinaryPilotDSN(t *testing.T) {
	const want = "managed records require the protected opener"
	for _, dsn := range []string{"file:/private/var/db/syseng-codebasegraph-needs/records/state.sqlite?mode=ro", "file:%2Fprivate%2Fvar%2Fdb%2Fsyseng-codebasegraph-needs%2Frecords%2Fstate.sqlite?mode=ro"} {
		if _, err := policySQLiteURL(dsn); err == nil || err.Error() != want {
			t.Errorf("ordinary policy pool did not refuse protected location: %v", err)
		}
		if err := RunWithReadiness(t.Context(), dsn, bc.ProjectRecordsPort{}, nil); err == nil || err.Error() != want {
			t.Errorf("ordinary records service attempted database open: %v", err)
		}
	}
}

func TestNoDiagnosticOpenInCodebaseGraph(t *testing.T) {
	if _, err := policySQLiteURL(testDiagnosticRoot + "/records/state.sqlite"); err == nil {
		t.Fatal("tagged build accepts diagnostic database")
	}
}
