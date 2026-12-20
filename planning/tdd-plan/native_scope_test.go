package main

import (
	"encoding/json"
	"testing"
)

func TestNativeScopeProjection(t *testing.T) {
	t.Setenv("SYSENG_ACCEPTANCE", "1")
	const pin = "7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd"
	const id = "DesktopDeployment.UC01.VM.P5"
	task := map[string]any{"group": "DesktopDeployment", "label": id, "outcome": "Verify independent freshness and exclusive writer rights. Fence actual writer entry, persist uncertainty before effects and reconcile by original key after crashes. Never repeat an uncertain write. Deny stale or unavailable authority.", "model": []string{"MacOSManagedFirstNeeds"}, "prerequisites": []string{}}
	plan, _ := json.Marshal(map[string]any{"modelRevision": pin, "tasks": map[string]any{id: task}})
	scaffold, _ := json.Marshal(scaffoldFixture(pin, []map[string]any{}))
	rows, err := withRedGreen(plan, scaffold, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{id, id + ".red"} {
		value, err := taskText(rows[key], "acceptanceId")
		if err != nil || value == "" {
			t.Fatalf("native acceptance absent for %s", key)
		}
	}
}
