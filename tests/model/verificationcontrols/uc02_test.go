package verificationcontrols

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

const planningData = "testdata/UC02/"

type planScenario struct {
	Name, File, Kind      string
	Flags, Ordered, Moves []string
	Saves, Returns, Count int
	Steps                 []struct {
		Label                   string
		Required, Absent, Lists []string
		Expected                map[string]any
	}
}

func TestUC02Workflow(t *testing.T)  { exercisePlanning(t, false) }
func TestUC02Lifecycle(t *testing.T) { exercisePlanning(t, true) }

func exercisePlanning(t *testing.T, life bool) {
	var scenarios []planScenario
	if err := json.Unmarshal([]byte(solver.Read(t, planningData+"cases.json")), &scenarios); err != nil || len(scenarios) != 17 {
		t.Fatalf("planning scenarios: %v", err)
	}
	revisions := solver.Read(t, planningData+"revisions.sysml.txt")
	calls := 0
	for _, s := range scenarios {
		if (len(s.Moves) > 0) != life {
			continue
		}
		calls += len(s.Steps) + len(s.Moves)/2
		t.Run(s.Name, func(t *testing.T) {
			source := strings.Replace(solver.Read(t, planningData+s.File), "[[revisions]]", revisions, 1)
			c := checked(t, source, s.Flags, nil, 1)[0]
			var tokens []string
			for _, line := range c.Lines {
				if m := solver.Token.FindStringSubmatch(line); m != nil {
					tokens = append(tokens, m[1])
				}
			}
			if life {
				s.lifecycle(t, c, tokens)
			} else {
				s.workflow(t, c, tokens)
			}
		})
	}
	if life && calls != 27 || !life && calls != 43 {
		t.Fatalf("unexpected call count %d", calls)
	}
}

func (s planScenario) lifecycle(t *testing.T, c check, tokens []string) {
	var moves []string
	for _, line := range c.Lines {
		if m := transition.FindStringSubmatch(line); m != nil {
			moves = append(moves, m[1])
		}
		if strings.Contains(line, "consumed by no transition") || strings.Contains(line, "choice step") {
			t.Fatal(line)
		}
	}
	if !slices.Equal(moves, s.Moves) {
		t.Errorf("moves %v want %v", moves, s.Moves)
	}
	for action, n := range map[string]int{"admitCall": len(moves) / 2, "saveCandidate": s.Saves, "returnSavedPlan": s.Returns} {
		if got := slicesCount(tokens, action); got != n {
			t.Errorf("%s ran %d times want %d", action, got, n)
		}
	}
	pins := solver.Pins(c)
	for i := range s.Count {
		name := fmt.Sprintf("observed%d", i)
		if pins[name] != "true" {
			t.Errorf("%s got %q", name, pins[name])
		}
	}
}

func (s planScenario) workflow(t *testing.T, c check, tokens []string) {
	pins := solver.Pins(c)
	values := map[string]any{}
	for i, step := range s.Steps {
		index := strconv.Itoa(i + 1)
		a, b := slices.Index(tokens, step.Label), slices.Index(tokens, "inspect"+index)
		if a < 0 || b <= a {
			t.Fatalf("missing trace for %s", step.Label)
		}
		trace := tokens[a+1 : b]
		for _, action := range step.Absent {
			if slices.Contains(trace, action) {
				t.Errorf("%s unexpectedly executed %s", step.Label, action)
			}
		}
		for _, action := range step.Required {
			pos := slices.Index(trace, action)
			if pos < 0 {
				t.Fatalf("%s missing ordered action %s", step.Label, action)
			}
			trace = trace[pos+1:]
		}
		for key, want := range step.Expected {
			pin := key + index
			var got any
			if err := json.Unmarshal([]byte(pins[pin]), &got); err != nil {
				t.Fatalf("%s: %v", pin, err)
			}
			if slices.Contains(step.Lists, key) {
				if got == nil {
					got = []any{}
				} else if _, ok := got.([]any); !ok {
					got = []any{got}
				}
			}
			values[pin] = got
			if want == nil {
				continue
			}
			if key == "selections" {
				got = sortedPlan(got)
				want = sortedPlan(want)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s got %v want %v", pin, got, want)
			}
		}
	}
	s.comparePlans(t, values)
}

func sortedPlan(value any) []any {
	result := slices.Clone(value.([]any))
	slices.SortFunc(result, func(a, b any) int { return strings.Compare(a.(string), b.(string)) })
	return result
}
