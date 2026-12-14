package main

import (
	"encoding/json"

	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/discovery"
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

func TestGeneratedPlanJSONIncludesBehaviorObligations(t *testing.T) {
	plan := generatedPlan{BehaviorObligations: []discovery.Obligation{{
		ID: "Behavior.VC-UC02-01", Parent: "Planning.UC02", Owner: "Syseng.broker.planning",
		Outcome: "Verify model case ModelCaseOne.", Cases: []string{"VC-UC02-01"},
	}}}
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"behaviorObligations"`) || !strings.Contains(string(data), `"Behavior.VC-UC02-01"`) {
		t.Fatalf("generated plan omitted behavior obligations: %s", data)
	}
	var decoded struct {
		BehaviorObligations []discovery.Obligation `json:"behaviorObligations"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.BehaviorObligations) != 1 || decoded.BehaviorObligations[0].Parent != "Planning.UC02" {
		t.Fatalf("behavior obligation JSON fields are not compatible: %#v", decoded.BehaviorObligations)
	}
}

func discoveryTestManifest(t *testing.T, model string, cases ...map[string]any) []byte {
	t.Helper()
	files := make(map[string]string, len(cases))
	for _, record := range cases {
		if path, ok := record["path"].([]string); ok {
			files[strings.Join(path, "/")] = strings.Repeat("a", 64)
		}
	}
	data, err := json.Marshal(map[string]any{
		"model": model, "nativeReplay": true, "files": files, "verification": cases,
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func taskRecordFixture(t *testing.T, fields map[string]any) *taskRecord {
	t.Helper()
	data, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jsonObject(data)
	if err != nil {
		t.Fatal(err)
	}
	return &taskRecord{fields: decoded}
}
