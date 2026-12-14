package main

import (
	"strings"
	"testing"
)

func TestDiscoverPlanBehaviorsFlagsManifestFromAnotherModel(t *testing.T) {
	const revision = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	manifest := discoveryTestManifest(t, "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", map[string]any{
		"id": "VC-UC02-01", "model": "ModelCaseOne", "owner": []string{"Syseng", "broker", "planning"},
		"path":      []string{"tests", "Syseng", "broker", "planning", "UC02", "case_one_test.go"},
		"procedure": "CaseOneProcedure", "requirements": []string{"R-UC02-01"}, "goTestPassed": true,
	})
	green := taskRecordFixture(t, map[string]any{
		"phase": "green", "group": "Planning", "prerequisites": []string{},
		"verificationCases": []string{"VC-UC02-01"},
	})
	got, err := discoverPlanBehaviors(map[string]*taskRecord{"Planning.UC02": green}, revision, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !strings.Contains(got[0].Unresolved, "does not match") {
		t.Fatalf("mismatched manifest obligation = %#v", got)
	}
}
