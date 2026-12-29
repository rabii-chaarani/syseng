package verificationcontrols

import (
	"fmt"
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestUC09Lifecycle(t *testing.T) {
	base := []struct {
		name, outcome string
		counterparts  []string
	}{
		{"forward", "", []string{"a", "b"}},
		{"fromAction", "", []string{"f", "g"}},
		{"missing", "clarify", nil},
		{"ambiguous", "clarify", nil},
		{"corrected", "", []string{"fresh"}},
		{"inScope", "gap", nil},
		{"outside", "outside", nil},
		{"unknown", "gap", nil},
	}
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprintf("reverse_%t", reverse), func(t *testing.T) {
			cases := slices.Clone(base)
			if reverse {
				slices.Reverse(cases)
			}
			testUC09LifecycleOrder(t, cases, reverse)
		})
	}
}

func testUC09LifecycleOrder(t *testing.T, cases []struct {
	name, outcome string
	counterparts  []string
}, reverse bool) {
	t.Helper()
	flags := []string{"-trace", "-schedule", "declared"}
	for _, c := range cases {
		flags = append(flags, "-instantiate", "UC09Fixture::"+c.name)
	}
	flags = append(flags, "-action", "UC09Fixture::inspect", "-advance", "2")
	fixture := "testdata/UC09_lifecycle_forward.sysml"
	if reverse {
		fixture = "testdata/UC09_lifecycle_reverse.sysml"
	}
	r, code := solver.RunInputs(t, solver.Read(t, fixture), flags, []string{"../../model"})
	check := solver.RequireChecks(t, r, code, 1)[0]
	pins := solver.Pins(check)
	if strings.Contains(strings.Join(check.Lines, "\n"), "transition:") {
		t.Fatal("inspection action unexpectedly changed lifecycle state")
	}
	var starts int
	for _, line := range r.Output {
		if line == "[trace] enter: evaluating (entry action)" {
			starts++
		}
	}
	if starts != len(cases) {
		t.Fatalf("got %d state entries, want %d", starts, len(cases))
	}
	branchToken := regexp.MustCompile(`token \d+@(resolveSelection|requestClarification|qualifyLinks|presentCounterparts|reportGap|present)\b`)
	replyWrite := regexp.MustCompile(`stmt assign retainedReply\n\[trace\]\s+eval chain reply -> (instance#\d+)`)
	movesPattern := regexp.MustCompile(`transition: (\w+ -> \w+)`)
	retained := regexp.MustCompile(`(?s)leave action node: state behavior evaluate.*eval feature retainedReply -> (instance#\d+)\b.*eval invoke notEmpty -> true.*enter: answered`)
	cursor := 0
	for _, want := range cases {
		t.Run(want.name, func(t *testing.T) {
			start := -1
			for i := cursor; i < len(r.Output); i++ {
				if r.Output[i] == "[trace] enter: evaluating (entry action)" {
					start = i
					break
				}
			}
			if start < 0 {
				t.Fatal("missing lifecycle entry")
			}
			marker := "✓ Created instance of UC09Fixture::" + want.name
			end := -1
			for i := start; i < len(r.Output); i++ {
				if r.Output[i] == marker {
					end = i
					break
				}
			}
			if end < 0 {
				t.Fatalf("missing creation marker %q", marker)
			}
			cursor = end + 1
			entry := strings.Join(r.Output[start:end], "\n")
			var branches []string
			for _, match := range branchToken.FindAllStringSubmatch(entry, -1) {
				branches = append(branches, match[1])
			}
			path := []string{"resolveSelection", "qualifyLinks", "reportGap", "present"}
			if len(want.counterparts) != 0 {
				path[2] = "presentCounterparts"
			}
			if want.outcome == "clarify" {
				path = []string{"resolveSelection", "requestClarification"}
			}
			if !slices.Equal(branches, path) {
				t.Errorf("branches %v want %v", branches, path)
			}
			writes := replyWrite.FindAllStringSubmatch(entry, -1)
			if len(writes) != 1 {
				t.Fatalf("retained reply writes %v", writes)
			}
			afterWrite := strings.SplitN(entry, "stmt assign retainedReply", 2)[1]
			observed := retained.FindStringSubmatch(afterWrite)
			if observed == nil || observed[1] != writes[0][1] {
				t.Errorf("reply was not retained before the answered transition: %q", afterWrite)
			}
			moves := movesPattern.FindAllStringSubmatch(entry, -1)
			if len(moves) != 1 || moves[0][1] != "evaluating -> answered" {
				t.Errorf("transitions %v", moves)
			}
			wantFields := map[string][]string{
				"counterparts":     want.counterparts,
				"clarificationFor": {},
				"traceGapFor":      {},
				"outsideScopeFor":  {},
			}
			switch want.outcome {
			case "clarify":
				wantFields["clarificationFor"] = []string{"selected"}
			case "gap":
				wantFields["traceGapFor"] = []string{"selected"}
			case "outside":
				wantFields["traceGapFor"] = []string{"selected"}
				wantFields["outsideScopeFor"] = []string{"selected"}
			}
			for field, expected := range wantFields {
				got := uc09StringList(t, pins[want.name+"_"+field])
				slices.Sort(got)
				slices.Sort(expected)
				if !slices.Equal(got, expected) {
					t.Errorf("%s got %v want %v", field, got, expected)
				}
			}
		})
	}
	if strings.Contains(strings.Join(r.Output[cursor:], "\n"), "transition:") {
		t.Fatal("unexpected transition after lifecycle instances completed")
	}
}
