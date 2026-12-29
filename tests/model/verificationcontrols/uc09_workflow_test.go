package verificationcontrols

import (
	"encoding/json"
	"fmt"
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
	"slices"
	"strconv"
	"testing"
)

func TestUC09Workflow(t *testing.T) {
	type scenario struct {
		selection string
		fields    map[string][]string
		actions   []string
	}
	matched := func(selection string, counterparts []string) scenario {
		return scenario{selection, map[string][]string{
			"counterparts": counterparts,
		}, []string{"resolveSelection", "assess", "qualifyLinks", "presentCounterparts", "present"}}
	}
	gap := func(selection string) scenario {
		return scenario{selection, map[string][]string{"traceGapFor": {selection}}, []string{"resolveSelection", "assess", "qualifyLinks", "reportGap", "present"}}
	}
	clarify := func(selection string) scenario {
		return scenario{selection, map[string][]string{"clarificationFor": {selection}}, []string{"resolveSelection", "requestClarification"}}
	}
	cases := []scenario{matched("function", []string{"a", "b"}), matched("action", []string{"f", "g"})}
	for _, selection := range []string{"missing", "in scope", "outside", "unknown"} {
		cases = append(cases, matched("function", []string{"a", "b"}))
		if selection == "missing" {
			cases = append(cases, clarify(selection))
		} else {
			caseValue := gap(selection)
			if selection == "outside" {
				caseValue.fields["outsideScopeFor"] = []string{selection}
			}
			cases = append(cases, caseValue)
		}
	}
	if len(cases) != 10 {
		t.Fatalf("got %d cases, want 10", len(cases))
	}
	r, code := solver.RunInputs(t, solver.Read(t, "testdata/UC09_workflow.sysml"), []string{"-trace", "-action", "UC09Trace::exercise"}, []string{"../../model"})
	c := solver.RequireChecks(t, r, code, 1)[0]
	pins := solver.Pins(c)
	var tokens []string
	actions := map[string]bool{}
	for _, want := range cases {
		for _, action := range want.actions {
			actions[action] = true
		}
	}
	for _, line := range c.Lines {
		if m := actionToken.FindStringSubmatch(line); m != nil {
			tokens = append(tokens, m[1])
		}
	}
	for i, want := range cases {
		t.Run(fmt.Sprintf("call_%d_%s", i, want.selection), func(t *testing.T) {
			for field, expected := range map[string][]string{
				"counterparts": want.fields["counterparts"], "clarificationFor": want.fields["clarificationFor"],
				"traceGapFor": want.fields["traceGapFor"], "outsideScopeFor": want.fields["outsideScopeFor"],
			} {
				got := uc09StringList(t, pins[field+strconv.Itoa(i)])
				slices.Sort(got)
				slices.Sort(expected)
				if !slices.Equal(got, expected) {
					t.Errorf("%s got %v want %v", field, got, expected)
				}
			}
			start, end := slices.Index(tokens, fmt.Sprintf("call%d", i)), slices.Index(tokens, fmt.Sprintf("inspect%d", i))
			if start < 0 || end <= start {
				t.Fatalf("missing trace for call %d", i)
			}
			var got []string
			for _, token := range tokens[start+1 : end] {
				if actions[token] {
					got = append(got, token)
				}
			}
			if !slices.Equal(got, want.actions) {
				t.Errorf("actions %v want %v", got, want.actions)
			}
		})
	}
}

func uc09StringList(t *testing.T, raw string) []string {
	t.Helper()
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err == nil {
		return values
	}
	var value string
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatalf("invalid string collection %q: %v", raw, err)
	}
	return []string{value}
}
