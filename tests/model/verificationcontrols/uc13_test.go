package verificationcontrols

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type editReply struct{ Targets, Gaps []string }

func (want editReply) assert(t *testing.T, pins map[string]string, prefix, status string) {
	t.Helper()
	if pins[prefix+status] != fmt.Sprint(len(want.Gaps) == 0) {
		t.Errorf("%s status %q, gaps %v", prefix, pins[prefix+status], want.Gaps)
	}
	for field, expected := range map[string][]string{"gaps": want.Gaps, "targets": want.Targets} {
		raw := []byte(pins[prefix+field])
		var got []string
		if err := json.Unmarshal(raw, &got); err != nil {
			var one string
			if err := json.Unmarshal(raw, &one); err != nil {
				t.Fatalf("%s%s: %v", prefix, field, err)
			}
			got = []string{one}
		}
		slices.Sort(got)
		slices.Sort(expected)
		if !slices.Equal(got, expected) {
			t.Errorf("%s%s got %v want %v", prefix, field, got, expected)
		}
	}
}

func (want editReply) path() []string {
	terminal := "returnComplete"
	if len(want.Gaps) > 0 {
		terminal = "returnIncomplete"
	}
	return []string{"resolve", "matchRoles", "assessUniqueness", "prepareReply", terminal}
}

var actionToken = regexp.MustCompile(`token \d+@(\w+)`)

func editEvents(checks []check, lifecycle bool) []string {
	var events []string
	tracked := []string{"resolve", "matchRoles", "assessUniqueness", "prepareReply", "returnIncomplete", "returnComplete"}
	if !lifecycle {
		tracked = append(tracked, "inspect")
	}
	for _, c := range checks {
		for _, line := range c.Lines {
			if token := actionToken.FindStringSubmatch(line); token != nil && slices.Contains(tracked, token[1]) {
				events = append(events, token[1])
			} else if lifecycle && strings.Contains(line, "stmt assign reply") {
				events = append(events, "retainReply")
			} else if _, move, ok := strings.Cut(line, "transition: "); lifecycle && ok {
				events = append(events, move)
			}
		}
	}
	return events
}

func editPins(c check) map[string]string {
	pins := map[string]string{}
	for _, p := range c.Values {
		pins[p.Name] = p.Value
	}
	return pins
}

func TestUC13Workflow(t *testing.T) {
	var cases []struct {
		Name, Intent, Evidence string
		editReply
	}
	if err := json.Unmarshal([]byte(read(t, "testdata/UC13.json")), &cases); err != nil || len(cases) != 7 {
		t.Fatalf("cases %d: %v", len(cases), err)
	}
	template := read(t, "testdata/UC13_workflow.sysml.tmpl")
	inputs := []string{"../../model/architecture/system.sysml", "../../model/needs/stakeholders.sysml", "../../model/needs/needs.sysml", "../../model/use_cases/UC13.sysml", "../../model/behaviour/workflows/UC13"}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			r, code := runInputs(t, fmt.Sprintf(template, c.Intent, c.Evidence), []string{"-trace", "-action", "UC13Trace::exercise"}, inputs)
			reports := requireChecks(t, r, code, 1)
			c.assert(t, editPins(reports[0]), "observed_", "complete")
			if got, want := editEvents(reports, false), append(c.path(), "inspect"); !slices.Equal(got, want) {
				t.Fatalf("events %v want %v", got, want)
			}
		})
	}
}
