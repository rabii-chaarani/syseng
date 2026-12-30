package uc12open

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const impactData = "testdata/UC12/"

func checkImpactPins(t *testing.T, c solver.Check, want map[string]any) {
	t.Helper()
	pins := map[string]string{}
	for _, pin := range c.Values {
		if _, tracked := want[pin.Name]; !tracked {
			continue
		}
		if _, duplicate := pins[pin.Name]; duplicate {
			t.Fatalf("duplicate observation %s", pin.Name)
		}
		pins[pin.Name] = pin.Value
	}
	for key, target := range want {
		var value any
		if err := json.Unmarshal([]byte(pins[key]), &value); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if _, list := target.([]any); list {
			if _, ok := value.([]any); !ok {
				if value == nil {
					value = []any{}
				} else {
					value = []any{value}
				}
			}
		}
		if !reflect.DeepEqual(value, target) {
			t.Errorf("%s got %v want %v", key, value, target)
		}
	}
}

func impactOrder(t *testing.T, c solver.Check, partial, life bool) {
	t.Helper()
	want := []string{"bindSubmittedEvidence", "resolveChange", "establishDirectEffects", "traceDependencies"}
	if life {
		want = []string{"resolve", "bindSubmittedEvidence", "resolveChange", "establishDirectEffects", "assess", "traceDependencies"}
	}
	if partial {
		want = append(want, "returnPartial")
	} else {
		want = append(want, "returnComplete")
	}
	if life {
		want = append(want, "reply")
	}
	var got []string
	limit := 1
	if life {
		limit = -1
	}
	for _, line := range c.Lines {
		for _, m := range solver.Token.FindAllStringSubmatch(line, limit) {
			if slices.Contains(want, m[1]) || m[1] == "returnPartial" || m[1] == "returnComplete" {
				got = append(got, m[1])
			}
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestUC12Workflow(t *testing.T) {
	var cases []struct {
		Name    string
		Pins    map[string]any
		Partial bool
	}
	if err := json.Unmarshal([]byte(solver.Read(t, impactData+"workflow.json")), &cases); err != nil || len(cases) != 11 {
		t.Fatalf("invalid expectations: %v", err)
	}
	inputs := []string{"../../model/architecture/system.sysml", "../../model/needs", "../../model/use_cases/UC12.sysml", "../../model/behaviour/workflows/UC12"}
	for _, s := range cases {
		t.Run(s.Name, func(t *testing.T) {
			r, code := solver.RunInputs(t, solver.Read(t, impactData+s.Name+".sysml"), []string{"-trace", "-action", "UC12Trace::exercise"}, inputs)
			c := solver.RequireChecks(t, r, code, 1)[0]
			s.Pins["partial"] = s.Partial
			checkImpactPins(t, c, s.Pins)
			impactOrder(t, c, s.Partial, false)
		})
	}
}

func TestUC12Lifecycle(t *testing.T) {
	var want struct {
		States []struct{ Name, Terminal string }
		Pins   map[string]any
	}
	if err := json.Unmarshal([]byte(solver.Read(t, impactData+"lifecycle.json")), &want); err != nil || len(want.States) != 6 {
		t.Fatalf("invalid lifecycle: %v", err)
	}
	flags := []string{"-trace", "-schedule", "declared"}
	for _, s := range want.States {
		flags = append(flags, "-instantiate", "LifeFixture::"+s.Name)
	}
	flags = append(flags, "-action", "LifeFixture::drive", "-advance", "2")
	r, code := solver.RunInputs(t, solver.Read(t, impactData+"lifecycle.sysml"), flags, []string{"../../model"})
	c := solver.RequireChecks(t, r, code, 1)[0]
	checkImpactPins(t, c, want.Pins)
	probe := solver.Read(t, impactData+"probe.sysml")
	for _, s := range want.States {
		t.Run(s.Name, func(t *testing.T) {
			r, code := solver.RunInputs(t, probe, []string{"-trace", "-state", "LifeFixture::" + s.Name + "Inputs", "-advance", "1"}, []string{"../../model"})
			c := solver.RequireChecks(t, r, code, 1)[0]
			var moves []string
			trace := strings.Join(c.Lines, "\n")
			for _, m := range regexp.MustCompile(`\[trace\] transition: (\w+ -> \w+)`).FindAllStringSubmatch(trace, -1) {
				moves = append(moves, m[1])
			}
			if !slices.Equal(moves, []string{"assessing -> " + s.Terminal}) || !strings.Contains(trace, "Current state: "+s.Terminal) {
				t.Fatalf("terminal %s, moves %v", s.Terminal, moves)
			}
			reply, save, end := strings.Index(trace, "@reply"), strings.Index(trace, "stmt assign retained"), strings.Index(trace, "transition: assessing")
			if strings.Count(trace, "stmt assign retained") != 1 || reply < 0 || reply >= save || save >= end {
				t.Fatal("reply retention out of order")
			}
			impactOrder(t, c, s.Terminal == "partialReported", true)
		})
	}
}
