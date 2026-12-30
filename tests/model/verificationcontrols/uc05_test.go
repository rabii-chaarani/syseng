package verificationcontrols

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

func TestUC05Workflow(t *testing.T)  { sourceGeneration(t, "workflow") }
func TestUC05Lifecycle(t *testing.T) { sourceGeneration(t, "lifecycle") }

func sourceGeneration(t *testing.T, kind string) {
	path := "testdata/UC05/" + kind
	var want struct {
		Pins                    map[string]any
		Paths                   [][]string
		Tracked, Moves, Actions []string
		Ignored                 int
	}
	if err := json.Unmarshal([]byte(solver.Read(t, path+".json")), &want); err != nil {
		t.Fatal(err)
	}
	flags := []string{"-trace", "-action", "UC05Trace::exercise"}
	if kind == "lifecycle" {
		flags = []string{"-trace", "-schedule", "declared"}
		for i := range 11 {
			flags = append(flags, "-instantiate", fmt.Sprintf("UC05StateTrace::invocation%d", i))
		}
		flags = append(flags, "-action", "UC05StateTrace::drive", "-advance", "2")
	}
	c := checked(t, solver.Read(t, path+".sysml"), flags, nil, 1)[0]
	assertGenerationPins(t, c, want.Pins, kind)
	if kind == "workflow" {
		if len(want.Paths) != 13 || len(want.Pins) != 143 {
			t.Fatal("incomplete generation expectations")
		}
		checkPaths(t, c.Lines, want.Paths, want.Tracked)
		return
	}
	trace := strings.Join(c.Lines, "\n")
	var moves, actions []string
	for _, m := range regexp.MustCompile(`\[trace\] transition: (\w+ -> \w+)`).FindAllStringSubmatch(trace, -1) {
		moves = append(moves, m[1])
	}
	for _, m := range solver.Token.FindAllStringSubmatch(trace, -1) {
		if slices.Contains(want.Tracked, m[1]) {
			actions = append(actions, m[1])
		}
	}
	if !slices.Equal(moves, want.Moves) || len(moves) != 22 || len(want.Pins) != 132 {
		t.Errorf("unexpected lifecycle %v", moves)
	}
	if !slices.Equal(actions, want.Actions) {
		t.Errorf("actions %v want %v", actions, want.Actions)
	}
	if strings.Contains(trace, "choice step") || strings.Count(trace, "SourceInvocationInput was consumed by no transition") != want.Ignored || want.Ignored != 4 {
		t.Fatal("ambiguous choice or unexpected extra dispatch")
	}
}
