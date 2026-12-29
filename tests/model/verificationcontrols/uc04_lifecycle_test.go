package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestUC04Lifecycle(t *testing.T) {
	cases := []struct {
		name, blocker string
		paths         []string
		actions       []string
	}{
		{"original", "", []string{"Core", "Core/Worker"}, []string{"readModel", "readRoute", "determineLayout", "layoutRoute", "deriveScaffold", "returnScaffold", "done"}},
		{"empty", "", nil, []string{"readModel", "readRoute", "determineLayout", "layoutRoute", "deriveScaffold", "returnScaffold", "done"}},
		{"unreadable", "read failed", nil, []string{"readModel", "readRoute", "reportReadBlocker", "done"}},
		{"layout", "ambiguous owner", nil, []string{"readModel", "readRoute", "determineLayout", "layoutRoute", "reportLayoutBlocker", "done"}},
		{"both", "read failed", nil, []string{"readModel", "readRoute", "reportReadBlocker", "done"}},
		{"corrected", "", []string{"Service", "Service/Worker"}, []string{"readModel", "readRoute", "determineLayout", "layoutRoute", "deriveScaffold", "returnScaffold", "done"}},
	}
	inputs := []string{
		"../../model/needs", "../../model/architecture/system.sysml", "../../model/use_cases/UC04.sysml",
		"../../model/requirements/UC04_requirements.sysml", "../../model/verification/UC04_verification.sysml",
		"../../model/behaviour/workflows/UC04_workflow.sysml", "../../model/behaviour/state_machines/UC04_lifecycle.sysml",
	}
	flags := []string{"-trace", "-schedule", "declared"}
	for _, c := range cases {
		flags = append(flags, "-instantiate", "Fixture::"+c.name)
	}
	flags = append(flags, "-action", "Fixture::inspect")
	r, code := solver.RunInputs(t, solver.Read(t, "testdata/UC04_lifecycle.sysml"), flags, inputs)
	c := solver.RequireChecks(t, r, code, 1)[0]
	pins := solver.Pins(c)
	if strings.Contains(strings.Join(r.Output, "\n"), "choice step") {
		t.Fatal("ambiguous lifecycle choice")
	}
	var starts []int
	for i, line := range r.Output {
		if line == "[trace] enter: executing (entry action)" {
			starts = append(starts, i)
		}
	}
	if len(starts) != len(cases) {
		t.Fatalf("got %d lifecycle entries, want %d", len(starts), len(cases))
	}
	for i, want := range cases {
		t.Run(want.name, func(t *testing.T) {
			end := len(r.Output)
			if i+1 < len(starts) {
				end = starts[i+1]
			}
			trace := r.Output[starts[i]:end]
			var steps, moves []string
			for _, line := range trace {
				if m := actionToken.FindStringSubmatch(line); m != nil {
					steps = append(steps, m[1])
				}
				if strings.HasPrefix(line, "[trace] transition:") {
					moves = append(moves, line)
				}
			}
			reads := 0
			for _, step := range steps {
				if step == "readModel" {
					reads++
				}
			}
			if len(steps) < len(want.actions) || !slices.Equal(steps[:len(want.actions)], want.actions) || reads != 1 {
				t.Errorf("actions %v want prefix %v and one readModel", steps, want.actions)
			}
			terminal := "scaffoldReturned"
			if want.blocker != "" {
				terminal = "generationBlocked"
			}
			if !slices.Equal(moves, []string{"[trace] transition: executing -> " + terminal}) {
				t.Errorf("transitions %v", moves)
			}
			done := -1
			for j, line := range trace {
				if strings.Contains(line, "token 1@done") {
					done = j
					break
				}
			}
			if done < 0 || len(moves) != 1 {
				t.Fatalf("missing completion or transition: done=%d moves=%v", done, moves)
			}
			var retained []string
			moveIndex := slices.Index(trace, moves[0])
			if moveIndex <= done {
				t.Fatal("transition preceded completion")
			}
			for _, line := range trace[done+1 : moveIndex] {
				if strings.Contains(line, "stmt assign") {
					retained = append(retained, strings.TrimSpace(line))
				}
			}
			if !slices.Equal(retained, []string{"[trace]   stmt assign scaffold", "[trace]   stmt assign blocker"}) {
				t.Errorf("retained reply writes %v", retained)
			}
			if pins[want.name+"_present"] != strconv.FormatBool(want.blocker == "") {
				t.Errorf("scaffold presence %q", pins[want.name+"_present"])
			}
			if got := pins[want.name+"_reason"]; got != blockerPin(want.blocker) {
				t.Errorf("blocker %v", got)
			}
			if got := pins[want.name+"_directories"]; got != strconv.Itoa(len(want.paths)) {
				t.Errorf("directory count %q", got)
			}
			for j := range want.paths {
				if got := pins[want.name+"_path"+strconv.Itoa(j)]; got != "true" {
					t.Errorf("directory path %d: %q", j, got)
				}
			}
		})
	}
}
