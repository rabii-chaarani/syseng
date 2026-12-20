package main

import (
	"testing"
)

func TestDiscoverPlanBehaviorsUsesOnlyPinnedGreenTasks(t *testing.T) {
	const revision = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	manifest := discoveryTestManifest(t, revision, map[string]any{
		"id": "VC-UC02-01", "model": "ModelCaseOne", "owner": []string{"Syseng", "broker", "planning"},
		"path":      []string{"tests", "Syseng", "broker", "planning", "UC02", "case_one_test.go"},
		"procedure": "CaseOneProcedure", "requirements": []string{"R-UC02-01"}, "goTestPassed": true,
	})
	green := taskRecordFixture(t, map[string]any{
		"phase": "green", "group": "Planning", "prerequisites": []string{"Planning.UC02.red"},
		"verificationCases": []string{"VC-UC02-01"},
	})
	red := taskRecordFixture(t, map[string]any{
		"phase": "red", "group": "Planning", "prerequisites": []string{},
		"verificationCases": []string{"VC-UC02-01"},
	})
	got, err := discoverPlanBehaviors(map[string]*taskRecord{
		"Planning.UC02": green, "Planning.UC02.red": red,
	}, revision, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d obligations, want one", len(got))
	}
	if got[0].Parent != "Planning.UC02" || got[0].Unresolved != "" ||
		len(got[0].Prerequisites) != 0 {
		t.Fatalf("discovered behavior = %#v", got[0])
	}
}
