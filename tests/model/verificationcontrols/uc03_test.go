package verificationcontrols

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

type componentTrace struct {
	Pins  map[string]any
	Paths [][]string
	Moves []string
}

func TestUC03Workflow(t *testing.T)  { exerciseComponents(t, "workflow") }
func TestUC03Lifecycle(t *testing.T) { exerciseComponents(t, "lifecycle") }

func exerciseComponents(t *testing.T, kind string) {
	path := "testdata/UC03/" + kind
	var expected componentTrace
	if err := json.Unmarshal([]byte(solver.Read(t, path+".json")), &expected); err != nil {
		t.Fatal(err)
	}
	flags := []string{"-trace", "-action", "UC03Trace::exercise"}
	if kind == "lifecycle" {
		flags = []string{"-trace", "-schedule", "declared"}
		for i := range 13 {
			flags = append(flags, "-instantiate", fmt.Sprintf("StateFixture::invocation%d", i))
		}
		flags = append(flags, "-action", "StateFixture::drive", "-advance", "2")
	}
	for _, mode := range []string{"setup", "comparison"} {
		t.Run(mode, func(t *testing.T) {
			source := strings.ReplaceAll(solver.Read(t, path+".sysml"), "StructureUse::MODE", "StructureUse::"+mode)
			c := checked(t, source, flags, nil, 1)[0]
			assertGenerationPins(t, c, expected.Pins, mode)
			if kind == "workflow" {
				expected.workflow(t, c.Lines)
			} else {
				expected.lifecycle(t, c.Lines)
			}
		})
	}
}

func (e componentTrace) workflow(t *testing.T, lines []string) {
	if len(e.Paths) != 12 {
		t.Fatal("expected 12 calls")
	}
	checkPaths(t, lines, e.Paths, []string{"checkReadability", "resolveSelection", "assessCategories", "returnStructure", "reportUnreadable", "reportSelection", "reportCategories", "identify", "acceptSelection", "returnFailure", "checkMemberships", "reply"})
}

func assertGenerationPins(t *testing.T, c check, expected map[string]any, mode string) {
	t.Helper()
	pins := solver.Pins(c)
	for name, want := range expected {
		var got any
		if err := json.Unmarshal([]byte(pins[name]), &got); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if list, ok := want.([]any); ok {
			values := []any{}
			if items, ok := got.([]any); ok {
				values = items
			} else if got != nil {
				values = append(values, got)
			}
			cmp := func(a, b any) int { return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)) }
			if !strings.Contains(name, "artifactPaths") && !strings.Contains(name, "artifactContents") {
				slices.SortFunc(values, cmp)
				slices.SortFunc(list, cmp)
			}
			got = values
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s got %v want %v", name, got, want)
		}
		if mode == "comparison" && strings.HasPrefix(name, "modules") && reflect.DeepEqual(got, []any{"Legacy"}) {
			t.Error("repository modules substituted")
		}
	}
}

func checkPaths(t *testing.T, lines []string, paths [][]string, tracked []string) {
	t.Helper()
	var tokens []string
	for _, line := range lines {
		if m := solver.Token.FindStringSubmatch(line); m != nil {
			tokens = append(tokens, m[1])
		}
	}
	for i, want := range paths {
		a, b := slices.Index(tokens, fmt.Sprintf("call%d", i)), slices.Index(tokens, fmt.Sprintf("inspect%d", i))
		if a < 0 || b <= a {
			t.Fatalf("missing boundaries for call %d", i)
		}
		var path []string
		for _, step := range tokens[a+1 : b] {
			if slices.Contains(tracked, step) {
				path = append(path, step)
			}
		}
		if !slices.Equal(path, want) {
			t.Errorf("call %d got %v want %v", i, path, want)
		}
	}
}

func (e componentTrace) lifecycle(t *testing.T, lines []string) {
	var moves []string
	ignored := 0
	counts := map[string]int{}
	for _, line := range lines {
		if m := transition.FindStringSubmatch(line); m != nil {
			moves = append(moves, m[1])
		}
		if strings.Contains(line, "GenerationRequest was consumed by no transition") {
			ignored++
		}
		if strings.Contains(line, "choice step") {
			t.Fatal("ambiguous choice")
		}
		for _, m := range solver.Token.FindAllStringSubmatch(line, -1) {
			counts[m[1]]++
		}
	}
	if !slices.Equal(moves, e.Moves) || len(moves) != 26 || ignored != 2 || counts["identify"] != 13 || counts["reply"]+counts["returnFailure"] != 13 {
		t.Errorf("moves %v, ignored %d, actions %v", moves, ignored, counts)
	}
}
