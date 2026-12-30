package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
	"slices"
	"strconv"
	"testing"
)

func TestUC04Workflow(t *testing.T) {
	cases := []struct {
		name, blocker string
		paths         []string
		actions       []string
	}{
		{"original", "", []string{"Core", "Core/Worker"}, []string{"readModel", "determineLayout", "deriveScaffold", "returnScaffold"}},
		{"moved", "", []string{"Service", "Service/Worker"}, []string{"readModel", "determineLayout", "deriveScaffold", "returnScaffold"}},
		{"read failure takes precedence", "model cannot be read", nil, []string{"readModel", "reportReadBlocker"}},
		{"layout failure", "owner of Worker is unresolved", nil, []string{"readModel", "determineLayout", "reportLayoutBlocker"}},
		{"corrected", "", []string{"Pipeline", "Pipeline/Stage", "Pipeline/Stage/Worker"}, []string{"readModel", "determineLayout", "deriveScaffold", "returnScaffold"}},
	}
	inputs := []string{"../../model/needs", "../../model/architecture/system.sysml", "../../model/use_cases/UC04.sysml", "../../model/behaviour/workflows/UC04_workflow.sysml"}
	r, code := solver.RunInputs(t, solver.Read(t, "testdata/UC04_workflow.sysml"), []string{"-trace", "-action", "UC04Trace::run"}, inputs)
	c := solver.RequireChecks(t, r, code, 1)[0]
	pins := solver.Pins(c)
	tokens := uc04Tokens(c.Lines)
	tracked := map[string]bool{}
	for _, c := range cases {
		for _, a := range c.actions {
			tracked[a] = true
		}
	}
	for i, want := range cases {
		t.Run(want.name, func(t *testing.T) {
			if got := pins["hasScaffold"+strconv.Itoa(i)]; got != strconv.FormatBool(want.blocker == "") {
				t.Errorf("scaffold presence %q", got)
			}
			if got := pins["reason"+strconv.Itoa(i)]; got != blockerPin(want.blocker) {
				t.Errorf("blocker %v", got)
			}
			if got := pins["count"+strconv.Itoa(i)]; got != strconv.Itoa(len(want.paths)) {
				t.Errorf("directory count %q", got)
			}
			for j := range want.paths {
				if got := pins["placement"+strconv.Itoa(j)+"_"+strconv.Itoa(i)]; got != "true" {
					t.Errorf("directory placement %d: %q", j, got)
				}
			}
			start, end := slices.Index(tokens, "call"+strconv.Itoa(i)), slices.Index(tokens, "inspect"+strconv.Itoa(i))
			if start < 0 || end <= start {
				t.Fatalf("missing trace for call %d", i)
			}
			var got []string
			for _, action := range tokens[start+1 : end] {
				if tracked[action] {
					got = append(got, action)
				}
			}
			if !slices.Equal(got, want.actions) {
				t.Errorf("actions %v want %v", got, want.actions)
			}
		})
	}
}

func uc04Tokens(lines []string) []string {
	var tokens []string
	for _, line := range lines {
		if m := actionToken.FindStringSubmatch(line); m != nil {
			tokens = append(tokens, m[1])
		}
	}
	return tokens
}

func blockerPin(blocker string) string {
	if blocker == "" {
		return "[]"
	}
	return strconv.Quote(blocker)
}
