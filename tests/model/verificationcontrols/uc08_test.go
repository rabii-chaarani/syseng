package verificationcontrols

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

const exerciseData = "testdata/UC08/"

func TestUC08Workflow(t *testing.T) {
	var cases []struct {
		Name string
		Path []string
		Pins map[string]any
	}
	if err := json.Unmarshal([]byte(solver.Read(t, exerciseData+"workflow.json")), &cases); err != nil || len(cases) != 10 {
		t.Fatalf("workflow expectations %v", err)
	}
	inputs, path := modelExcept(t, "behaviour/workflows/UC08/UC08_workflow.sysml")
	body, ok := strings.CutSuffix(strings.TrimSpace(solver.Read(t, path)), "}")
	if !ok {
		t.Fatal("missing workflow package terminator")
	}
	source := body + solver.Read(t, exerciseData+"workflow.sysml.txt")
	flags := []string{"-trace"}
	visible := map[string]bool{}
	expected := map[string]int{}
	for i, c := range cases {
		subject := "SysengUC08Workflow::" + c.Name
		flags = append(flags, "-action", subject)
		expected[subject] = i
		for _, step := range c.Path {
			visible[step] = true
		}
	}
	r, code := solver.RunInputs(t, source, flags, inputs)
	for _, result := range solver.RequireChecks(t, r, code, len(cases)) {
		i, ok := expected[result.Subject]
		if !ok {
			t.Fatalf("unexpected subject %s", result.Subject)
		}
		delete(expected, result.Subject)
		c := cases[i]
		t.Run(c.Name, func(t *testing.T) {
			var actions []string
			for _, step := range c.Pins["actions"].([]any) {
				actions = append(actions, step.(string))
			}
			verifyExerciseTrace(t, result, visible, c.Path, actions)
			verifyExercisePins(t, result, c.Pins)
		})
	}
}

func verifyExerciseTrace(t *testing.T, c check, visible map[string]bool, path, actions []string) {
	t.Helper()
	observed := map[string]string{"beginScenario": "begin", "sampleOnce": "sample", "sampleAgain": "sample", "finishScenario": "finish"}
	var steps, got []string
	for _, m := range solver.Token.FindAllStringSubmatch(strings.Join(c.Lines, "\n"), -1) {
		if visible[m[1]] {
			steps = append(steps, m[1])
		}
		if name, ok := observed[m[1]]; ok {
			got = append(got, name)
		}
	}
	if !slices.Equal(steps, path) || !slices.Equal(got, actions) {
		t.Errorf("got steps %v actions %v, want %v and %v", steps, got, path, actions)
	}
}

func verifyExercisePins(t *testing.T, c check, want map[string]any) {
	t.Helper()
	pins := solver.Pins(c)
	for k, v := range want {
		var got any
		if err := json.Unmarshal([]byte(pins[k]), &got); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		if _, list := v.([]any); list {
			if got == nil {
				got = []any{}
			} else if _, ok := got.([]any); !ok {
				got = []any{got}
			}
		}
		if !reflect.DeepEqual(got, v) {
			t.Errorf("%s got %v want %v", k, got, v)
		}
	}
}
