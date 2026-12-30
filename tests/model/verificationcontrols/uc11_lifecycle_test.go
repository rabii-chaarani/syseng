package verificationcontrols

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

type uc11LifecycleCase struct {
	Name     string         `json:"name"`
	Terminal string         `json:"terminal"`
	Actions  []string       `json:"actions"`
	Values   map[string]any `json:"values"`
}

func TestUC11Lifecycle(t *testing.T) {
	var orders map[string][]uc11LifecycleCase
	if err := json.Unmarshal([]byte(solver.Read(t, "testdata/UC11_lifecycle_expectations.json")), &orders); err != nil || len(orders["forward"]) != 11 || len(orders["reverse"]) != 11 {
		t.Fatalf("invalid lifecycle expectations: %v", err)
	}
	for _, order := range []string{"forward", "reverse"} {
		t.Run(order, func(t *testing.T) {
			fixture := "testdata/UC11_lifecycle_" + order + ".sysml"
			testUC11LifecycleOrder(t, solver.Read(t, fixture), orders[order])
		})
	}
}

func testUC11LifecycleOrder(t *testing.T, source string, cases []uc11LifecycleCase) {
	t.Helper()
	flags := []string{"-trace", "-schedule", "declared"}
	for _, c := range cases {
		flags = append(flags, "-instantiate", "UC11States::"+c.Name)
	}
	flags = append(flags, "-action", "UC11States::inspect", "-advance", "2")
	r, code := solver.RunInputs(t, source, flags, []string{"../../model"})
	check := solver.RequireChecks(t, r, code, 1)[0]
	pins := solver.Pins(check)
	remaining := strings.Join(r.Output, "\n")
	for i, want := range cases {
		t.Run(want.Name, func(t *testing.T) {
			marker := "✓ Created instance of UC11States::" + want.Name + "\n"
			end := strings.Index(remaining, marker)
			if end < 0 {
				t.Fatalf("missing creation marker %q", marker)
			}
			entry := remaining[:end]
			remaining = remaining[end+len(marker):]
			if got := strings.Count(entry, "enter: evaluating (entry action)"); got != 1 {
				t.Errorf("got %d lifecycle entries", got)
			}
			var route []string
			for _, match := range solver.Token.FindAllStringSubmatch(entry, -1) {
				token := match[1]
				if slices.Contains(want.Actions, token) {
					route = append(route, token)
				}
			}
			if !slices.Equal(route, want.Actions) {
				t.Errorf("actions %v want %v", route, want.Actions)
			}
			moves := uc11Transitions.FindAllStringSubmatch(entry, -1)
			if len(moves) != 1 || moves[0][1] != "evaluating -> "+want.Terminal {
				t.Errorf("transitions %v want evaluating -> %s", moves, want.Terminal)
			}
			write := strings.Index(entry, "stmt assign retainedReply\n")
			move := strings.Index(entry, "transition: evaluating -> "+want.Terminal)
			if strings.Count(entry, "stmt assign retainedReply\n") != 1 || write < 0 || move < 0 || write >= move {
				t.Errorf("reply not retained before transition to %s", want.Terminal)
			}
			if strings.Contains(entry, "choice step") {
				t.Error("ambiguous lifecycle choice")
			}
			if err := uc11ComparePins(pins, uc11IndexedValues(want.Values, i)); err != nil {
				t.Error(err)
			}
		})
	}
	if strings.Contains(remaining, "transition:") {
		t.Fatal("unexpected transition after all invocations completed")
	}
	if strings.Contains(strings.Join(check.Lines, "\n"), "transition:") {
		t.Fatal("inspection action unexpectedly changed lifecycle state")
	}
}

var uc11Transitions = regexp.MustCompile(`transition: (\w+ -> \w+)`)
