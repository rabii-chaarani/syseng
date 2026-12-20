package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAcceptanceDispatch(t *testing.T) {
	path, root := subtaskFixture(t), testPlanRoot(t)
	migrate(t, path, root)
	mustManage(t, path, "claim", "Other.red", "--agent", "worker")
	t.Setenv("SYSENG_ACCEPTANCE", "1")
	report := preview(t, path, root)
	raw, err := json.Marshal(report)
	requireSubtaskSuccess(t, err)
	if !strings.Contains(string(raw), `"historical_findings"`) || !strings.Contains(string(raw), "A.implement.red") {
		t.Errorf("missing historical review findings")
	}
	mustManage(t, path, "reconcile", "--root", root, "--expect", report.Revision)
	t.Setenv("SYSENG_ACCEPTANCE", "")
	for _, row := range mustManage(t, path, "ready").([]taskSummary) {
		if row.ID == "A.implement" {
			t.Error("implementation without approved behaviour and criteria was ready")
		}
	}
	mustReject(t, path, "acceptance", "claim", "A.implement", "--agent", "worker")
	mustReject(t, path, "acceptance", "resume", "Other.red", "--agent", "worker")
	mustReject(t, path, "acceptance", "complete", "Other.red", "--agent", "worker", "--evidence", "none")
	mustManage(t, path, "release", "Other.red", "--agent", "worker")
}
