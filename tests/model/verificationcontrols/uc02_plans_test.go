package verificationcontrols

import (
	"reflect"
	"testing"
)

func (s planScenario) comparePlans(t *testing.T, p map[string]any) {
	t.Helper()
	equal := func(key string, want any) {
		t.Helper()
		if !reflect.DeepEqual(p[key], want) {
			t.Errorf("%s got %v want %v", key, p[key], want)
		}
	}
	distinct := func(a, b string) {
		if p["id"+a] == p["id"+b] {
			t.Errorf("reused request identity %s and %s", a, b)
		}
	}
	same := func(a, b string) {
		for _, key := range []string{"observableOutcome", "prerequisites", "actions", "components", "interfaces", "verificationCases", "gapNotes"} {
			equal(key+a, p[key+b])
		}
	}
	tasks := []any{"Base", "Common", "Shared", "Report", "Review"}
	changed := []any{"Base", "Common", "Option", "Shared", "Report", "Review"}
	rules := []any{"shared interface", "include option"}
	deps := []any{"Common", "Shared"}
	plan := func(id, revision string, names []any) {
		equal("tasks"+id, names)
		var outcomes []any
		for _, task := range names {
			outcomes = append(outcomes, revision+" "+task.(string)+" ready")
		}
		equal("observableOutcome"+id, outcomes)
	}
	switch s.Kind {
	case "check_plans":
		distinct("1", "2")
		for _, id := range []string{"1", "2"} {
			plan(id, "old", tasks)
			equal("actions"+id, []any{"Compile"})
			equal("components"+id, []any{"Worker"})
			equal("interfaces"+id, []any{"Shared"})
			equal("verificationCases"+id, []any{"Check"})
			equal("prerequisites"+id, []any{"Base", "Common", "Shared", "Common", "Shared"})
			equal("gapNotes"+id, []any{"Missing action reference", "Missing component reference", "Missing interface reference", "Missing verification reference"})
			equal("reportPrerequisites"+id, deps)
			equal("reviewPrerequisites"+id, deps)
		}
	case "check_retries":
		for _, id := range []string{"6", "7"} {
			equal("tasks"+id, changed)
			equal("usedRules"+id, rules)
		}
		same("6", "7")
	case "check_verification_inputs":
		for _, id := range []string{"1", "5", "7", "2", "3", "9", "11"} {
			review := deps
			switch id {
			case "1", "5", "7":
				plan(id, "old", tasks)
			default:
				plan(id, "old", changed)
				equal("usedRules"+id, rules)
				review = []any{"Common", "Option", "Shared"}
			}
			for field, want := range map[string][]any{"reportPrerequisites": deps, "reviewPrerequisites": review} {
				if got := sortedPlan(p[field+id]); !reflect.DeepEqual(got, want) {
					t.Errorf("%s%s got %v want %v", field, id, got, want)
				}
			}
		}
		same("2", "3")
		distinct("2", "3")
	case "check_terminal":
		distinct("1", "3")
		var names []any
		for _, name := range s.Ordered {
			names = append(names, name)
		}
		plan("3", "new", names)
	default:
		t.Fatal("unknown plan scenario", s.Kind)
	}
}
