package verificationcontrols

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

func TestUC08Lifecycle(t *testing.T) {
	var want struct {
		Pins   map[string]any
		States []struct {
			Name, Terminal string
			Actions        []string
		}
		Providers map[string]string
	}
	if err := json.Unmarshal([]byte(solver.Read(t, exerciseData+"lifecycle.json")), &want); err != nil || len(want.States) != 8 || len(want.Pins) != 41 || len(want.Providers) != 4 {
		t.Fatalf("lifecycle expectations %v", err)
	}
	inputs, path := modelExcept(t, "behaviour/workflows/UC08/UC08_exercise.sysml")
	source := strings.ReplaceAll(solver.Read(t, path), "private import ScalarValues::String;", "private import ScalarValues::String; private import SequenceFunctions::isEmpty;")
	for name, provider := range want.Providers {
		marker := "    action def " + name + " {"
		if strings.Count(source, marker) != 1 {
			t.Fatalf("expected one %s", name)
		}
		start := strings.Index(source, marker)
		end := strings.Index(source[start:], "\n    }")
		if end < 0 {
			t.Fatalf("no closing brace for %s", name)
		}
		source = source[:start+end] + "\n" + provider + source[start+end:]
	}
	source += solver.Read(t, exerciseData+"lifecycle.sysml.txt")
	flags := []string{"-trace", "-schedule", "declared"}
	for _, s := range want.States {
		flags = append(flags, "-instantiate", "UC08LifeTrace::"+s.Name)
	}
	r, code := solver.RunInputs(t, source, append(flags, "-action", "UC08LifeTrace::drive", "-advance", "3"), inputs)
	verifyExercisePins(t, solver.RequireChecks(t, r, code, 1)[0], want.Pins)
	steps := []string{"readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario"}
	visible := map[string]bool{"reportUnreadable": true, "returnCompleted": true, "reportInterruption": true}
	for _, step := range steps {
		visible[step] = true
	}
	for _, s := range want.States {
		t.Run(s.Name, func(t *testing.T) {
			name := "UC08LifeTrace::" + s.Name + "State"
			r, code := solver.RunInputs(t, source, []string{"-trace", "-state", name, "-advance", "2"}, inputs)
			result := solver.RequireChecks(t, r, code, 1)[0]
			trace := strings.Join(result.Lines, "\n")
			moves := regexp.MustCompile(`transition: (\w+ -> \w+)`).FindAllStringSubmatch(trace, -1)
			if result.Subject != name || len(moves) != 1 || moves[0][1] != "evaluating -> "+s.Terminal || !strings.Contains(trace, "Current state: "+s.Terminal) {
				t.Fatalf("state %s moves %v", result.Subject, moves)
			}
			leaf := map[string]string{"blockedBeforeStart": "reportUnreadable", "completed": "returnCompleted", "interrupted": "reportInterruption"}[s.Terminal]
			path := steps
			if s.Terminal == "blockedBeforeStart" {
				path = steps[:1:1]
			}
			verifyExerciseTrace(t, result, visible, append(path, leaf), s.Actions)
			done, save, end := strings.Index(trace, "@"+leaf), strings.Index(trace, "stmt assign reply"), strings.Index(trace, "transition: evaluating")
			if strings.Count(trace, "stmt assign reply") != 1 || done < 0 || done >= save || save >= end {
				t.Error("reply retention out of order")
			}
		})
	}
	faulty := strings.ReplaceAll(source, "assign observed := new RunObservations(", "assign observed := if true ? () else new RunObservations(")
	r, code = solver.RunInputs(t, faulty, []string{"-trace", "-state", "UC08LifeTrace::emptyRunState", "-advance", "2"}, inputs)
	if code != 2 || r.Exit == nil || *r.Exit != 2 || len(r.Checks) != 1 || r.Checks[0].Status != "unresolved" {
		t.Fatalf("missing observation guard: exit %d", code)
	}
	lines := r.Checks[0].Lines
	trace := strings.Join(lines[max(0, len(lines)-7):], "\n")
	if !strings.Contains(trace, "decision node runRoute has no true guard") || !strings.Contains(trace, "Current state: evaluating") {
		t.Errorf("unexpected missing observation diagnostic %s", trace)
	}
}
