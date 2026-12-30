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

type uc07Material struct {
	Architecture     []string `json:"architecture"`
	Interfaces       []string `json:"interfaces"`
	Needs            []string `json:"needs"`
	Requirements     []string `json:"requirements"`
	Constraints      []string `json:"constraints"`
	EstablishedLinks []string `json:"establishedLinks"`
}

type uc07Case struct {
	Name       string       `json:"name"`
	HasReview  bool         `json:"hasReview"`
	Reason     []string     `json:"reason"`
	Material   uc07Material `json:"material"`
	DesignGaps []string     `json:"designGaps"`
	LinkGaps   []string     `json:"linkGaps"`
	Path       []string     `json:"path"`
}

var uc07TraceEvents = regexp.MustCompile(`token \d+@(\w+)|transition: reviewing -> (\w+)`)

func loadUC07(t *testing.T) []uc07Case {
	t.Helper()
	var cases []uc07Case
	if err := json.Unmarshal([]byte(solver.Read(t, "testdata/UC07.json")), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 8 {
		t.Fatalf("UC07 controls %d want 8", len(cases))
	}
	return cases
}

func uc07AssertReply(t *testing.T, c uc07Case, pins map[string]string, prefix string) {
	t.Helper()
	if pins[prefix+"hasReview"] != fmt.Sprint(c.HasReview) {
		t.Errorf("%shasReview got %q want %t", prefix, pins[prefix+"hasReview"], c.HasReview)
	}
	for field, want := range map[string][]string{
		"architecture": c.Material.Architecture, "interfaces": c.Material.Interfaces,
		"needs": c.Material.Needs, "requirements": c.Material.Requirements,
		"constraints": c.Material.Constraints, "establishedLinks": c.Material.EstablishedLinks,
		"reason": c.Reason, "designGaps": c.DesignGaps, "linkGaps": c.LinkGaps,
	} {
		uc06AssertStrings(t, pins, prefix+field, want)
	}
}

func TestUC07Workflow(t *testing.T) {
	cases := loadUC07(t)
	flags := []string{"-trace"}
	for _, c := range cases {
		flags = append(flags, "-action", "UC07Trace::"+c.Name)
	}
	inputs := []string{"../../model/library", "../../model/needs", "../../model/use_cases/UC07.sysml", "../../model/architecture", "../../model/behaviour/workflows/UC07_workflow.sysml"}
	r, code := solver.RunInputs(t, solver.Read(t, "testdata/UC07_workflow.sysml"), flags, inputs)
	checks := solver.RequireChecks(t, r, code, len(cases))
	expected := make(map[string]uc07Case, len(cases))
	for _, c := range cases {
		expected[c.Name] = c
	}
	seen := make(map[string]bool, len(cases))
	tracked := map[string]bool{}
	for _, scenario := range cases {
		for _, action := range scenario.Path {
			tracked[action] = true
		}
	}
	for _, check := range checks {
		_, name, ok := strings.Cut(check.Subject, "::")
		if !ok {
			t.Fatalf("unexpected subject %q", check.Subject)
		}
		c, ok := expected[name]
		if !ok || seen[name] {
			t.Fatalf("unexpected or duplicate UC07 scenario %q", name)
		}
		seen[name] = true
		uc07AssertReply(t, c, solver.Pins(check), "")
		var got []string
		for _, line := range check.Lines {
			for _, match := range solver.Token.FindAllStringSubmatch(line, -1) {
				if tracked[match[1]] {
					got = append(got, match[1])
				}
			}
		}
		if !slices.Equal(got, c.Path) {
			t.Errorf("%s path %v want %v", name, got, c.Path)
		}
	}
	if len(seen) != len(cases) {
		t.Fatalf("executed %d UC07 workflow cases, want %d", len(seen), len(cases))
	}
}

func TestUC07Lifecycle(t *testing.T) {
	cases := loadUC07(t)
	for _, order := range []struct {
		name    string
		reverse bool
	}{{"forward", false}, {"reverse", true}} {
		ordered := slices.Clone(cases)
		if order.reverse {
			slices.Reverse(ordered)
		}
		for _, traceEntry := range []bool{true, false} {
			kind, fixture := "retainedReplies", "testdata/UC07_lifecycle_"+order.name+"_reply.sysml"
			if traceEntry {
				kind, fixture = "stateAndActionTrace", "testdata/UC07_lifecycle_"+order.name+"_trace.sysml"
			}
			t.Run(order.name+"/"+kind, func(t *testing.T) {
				uc07LifecycleRun(t, ordered, fixture, traceEntry)
			})
		}
	}
}

func uc07LifecycleRun(t *testing.T, cases []uc07Case, fixture string, traceEntry bool) {
	t.Helper()
	flags := []string{"-trace", "-schedule", "declared"}
	var expectedOrder []string
	for _, c := range cases {
		flags = append(flags, "-instantiate", "Fixture::"+c.Name)
		terminal := "reviewPresented"
		if !c.HasReview {
			terminal = "blockerReported"
		}
		expectedOrder = append(expectedOrder, "reviewing")
		expectedOrder = append(expectedOrder, c.Path...)
		expectedOrder = append(expectedOrder, "completedWorkflow", "retainReply", terminal)
	}
	flags = append(flags, "-action", "Fixture::inspectAll", "-advance", "2")
	r, code := solver.RunInputs(t, solver.Read(t, fixture), flags, []string{"../../model"})
	checks := solver.RequireChecks(t, r, code, 1)
	check := checks[0]
	if strings.Contains(strings.Join(check.Lines, "\n"), "choice step") {
		t.Fatal("ambiguous lifecycle choice")
	}
	if traceEntry {
		var got []string
		tracked := map[string]bool{}
		for _, event := range expectedOrder {
			tracked[event] = true
		}
		for _, line := range check.Lines {
			if strings.Contains(line, "enter: reviewing (entry action)") {
				got = append(got, "reviewing")
			} else if strings.HasSuffix(line, "stmt assign reply") {
				got = append(got, "retainReply")
			} else if strings.Contains(line, "no active tokens") && len(got) > 0 && (got[len(got)-1] == "reportBlocker" || got[len(got)-1] == "presentReview") {
				got = append(got, "completedWorkflow")
			} else {
				for _, match := range uc07TraceEvents.FindAllStringSubmatch(line, -1) {
					event := match[1]
					if event == "" {
						event = match[2]
					}
					if tracked[event] {
						got = append(got, event)
					}
				}
			}
		}
		if !slices.Equal(got, expectedOrder) {
			t.Fatalf("events %v want %v", got, expectedOrder)
		}
		return
	}
	pins := solver.Pins(check)
	if len(pins) != len(check.Values) {
		t.Fatal("duplicate retained reply pin")
	}
	if len(pins) != len(cases)*10 {
		t.Fatalf("got %d retained pins, want %d", len(pins), len(cases)*10)
	}
	for _, c := range cases {
		uc07AssertReply(t, c, pins, c.Name+"_")
	}
}
