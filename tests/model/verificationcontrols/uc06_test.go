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

type uc06Context struct {
	Actions   []string `json:"actions"`
	Outcomes  []string `json:"outcomes"`
	Functions []string `json:"functions"`
	Gaps      []string `json:"gaps"`
}

type uc06WorkflowCase struct {
	Name           string   `json:"name"`
	Reason         string   `json:"reason"`
	ContextFeature string   `json:"contextFeature"`
	Supported      bool     `json:"supported"`
	Path           []string `json:"path"`
}

type uc06AcceptedSubmission struct {
	Selection []string `json:"selection"`
	Symptoms  []string `json:"symptoms"`
	Functions []string `json:"functions"`
}

type uc06LifecycleCase struct {
	Name           string                  `json:"name"`
	Reason         string                  `json:"reason"`
	ContextFeature string                  `json:"contextFeature"`
	Supported      bool                    `json:"supported"`
	Accepted       *uc06AcceptedSubmission `json:"accepted"`
}

type uc06Suite struct {
	Contexts  map[string]uc06Context `json:"contexts"`
	Workflow  []uc06WorkflowCase     `json:"workflow"`
	Lifecycle []uc06LifecycleCase    `json:"lifecycle"`
}

type uc06ExpectedPin struct {
	name    string
	strings []string
	boolean *bool
}

var uc06Transition = regexp.MustCompile(`transition: (\w+) -> (\w+)`)

func loadUC06(t *testing.T) uc06Suite {
	t.Helper()
	var suite uc06Suite
	if err := json.Unmarshal([]byte(solver.Read(t, "testdata/UC06.json")), &suite); err != nil {
		t.Fatal(err)
	}
	if len(suite.Contexts) != 3 || len(suite.Workflow) != 9 || len(suite.Lifecycle) != 8 {
		t.Fatalf("UC06 controls: contexts %d, workflow %d, lifecycle %d", len(suite.Contexts), len(suite.Workflow), len(suite.Lifecycle))
	}
	return suite
}

func uc06ValueMap(c solver.Check) map[string]string {
	values := make(map[string]string, len(c.Values))
	for _, value := range c.Values {
		if _, duplicate := values[value.Name]; duplicate {
			panic("duplicate UC06 pin " + value.Name)
		}
		values[value.Name] = value.Value
	}
	return values
}

func uc06AssertStrings(t *testing.T, pins map[string]string, name string, want []string) {
	t.Helper()
	var got []string
	if err := json.Unmarshal([]byte(pins[name]), &got); err != nil {
		var one string
		if err := json.Unmarshal([]byte(pins[name]), &one); err != nil {
			t.Fatalf("%s: invalid value %q: %v", name, pins[name], err)
		}
		got = []string{one}
	}
	got, want = slices.Clone(got), slices.Clone(want)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s got %v want %v", name, got, want)
	}
}

func uc06ContextFor(suite uc06Suite, name string) uc06Context {
	return suite.Contexts[name]
}

func TestUC06Workflow(t *testing.T) {
	suite := loadUC06(t)
	inputs := []string{"../../model/architecture/system.sysml", "../../model/needs", "../../model/use_cases/UC06.sysml", "../../model/behaviour/workflows/UC06"}
	r, code := solver.RunInputs(t, solver.Read(t, "testdata/UC06_workflow.sysml"), []string{"-trace", "-action", "UC06Trace::exercise"}, inputs)
	checks := solver.RequireChecks(t, r, code, 1)
	check := checks[0]
	pins := uc06ValueMap(check)
	for i, scenario := range suite.Workflow {
		context := uc06ContextFor(suite, scenario.ContextFeature)
		wantReason := optionalString(scenario.Reason)
		observed, expected := []string{}, []string{}
		if scenario.Supported {
			observed, expected = []string{"stuck"}, []string{"ready"}
		}
		for name, want := range map[string][]string{
			"actions": context.Actions, "outcomes": context.Outcomes, "functions": context.Functions, "gaps": context.Gaps,
			"clarification": wantReason, "observation": observed, "expected": expected,
		} {
			uc06AssertStrings(t, pins, fmt.Sprintf("%s%d", name, i), want)
		}
	}
	tokens := []string{}
	for _, line := range check.Lines {
		for _, match := range solver.Token.FindAllStringSubmatch(line, -1) {
			tokens = append(tokens, match[1])
		}
	}
	tracked := map[string]bool{}
	for _, scenario := range suite.Workflow {
		for _, action := range scenario.Path {
			tracked[action] = true
		}
	}
	for i, scenario := range suite.Workflow {
		callAt, inspectAt := slices.Index(tokens, fmt.Sprintf("call%d", i)), slices.Index(tokens, fmt.Sprintf("inspect%d", i))
		if callAt < 0 || inspectAt <= callAt {
			t.Fatalf("%s did not reach its observation: %v", scenario.Name, tokens)
		}
		var got []string
		for _, token := range tokens[callAt+1 : inspectAt] {
			if tracked[token] {
				got = append(got, token)
			}
		}
		if !slices.Equal(got, scenario.Path) {
			t.Errorf("%s path %v want %v", scenario.Name, got, scenario.Path)
		}
	}
}

func TestUC06Lifecycle(t *testing.T) {
	suite := loadUC06(t)
	r, code := solver.RunInputs(t, solver.Read(t, "testdata/UC06_lifecycle.sysml"), []string{"-trace", "-schedule", "declared", "-instantiate", "UC06States::call0", "-instantiate", "UC06States::call1", "-instantiate", "UC06States::call2", "-instantiate", "UC06States::call3", "-instantiate", "UC06States::call4", "-instantiate", "UC06States::call5", "-instantiate", "UC06States::call6", "-instantiate", "UC06States::call7", "-action", "UC06States::exercise", "-advance", "2"}, []string{"../../model"})
	checks := solver.RequireChecks(t, r, code, 1)
	check := checks[0]
	trace := strings.Join(check.Lines, "\n")
	var transitions []string
	for _, line := range check.Lines {
		for _, move := range uc06Transition.FindAllStringSubmatch(line, -1) {
			transitions = append(transitions, move[1]+" -> "+move[2])
		}
	}
	var wantTransitions, wantActions []string
	for _, scenario := range suite.Lifecycle {
		terminal, action := "contextReturned", "returnContext"
		if scenario.Reason != "" {
			terminal, action = "clarificationReturned", "returnClarification"
		}
		wantTransitions = append(wantTransitions, "awaitingSubmission -> investigating", "investigating -> "+terminal)
		wantActions = append(wantActions, "resolve", action)
	}
	if !slices.Equal(transitions, wantTransitions) {
		t.Errorf("transitions %v want %v", transitions, wantTransitions)
	}
	if count := strings.Count(trace, "InvestigationSubmission was consumed by no transition"); count != 2 {
		t.Errorf("rejected submissions %d want 2", count)
	}
	if strings.Contains(trace, "choice step") {
		t.Fatal("ambiguous lifecycle choice")
	}
	var actions []string
	for _, line := range check.Lines {
		for _, token := range solver.Token.FindAllStringSubmatch(line, -1) {
			if token[1] == "resolve" || token[1] == "returnContext" || token[1] == "returnClarification" {
				actions = append(actions, token[1])
			}
		}
	}
	if !slices.Equal(actions, wantActions) {
		t.Errorf("actions %v want %v", actions, wantActions)
	}
	pins := uc06ValueMap(check)
	var expected []uc06ExpectedPin
	addStrings := func(name string, value []string) {
		expected = append(expected, uc06ExpectedPin{name: name, strings: value})
	}
	addBoolean := func(name string, value bool) {
		expected = append(expected, uc06ExpectedPin{name: name, boolean: &value})
	}
	for i, scenario := range suite.Lifecycle {
		prefix := fmt.Sprintf("call%d_", i)
		context := uc06ContextFor(suite, scenario.ContextFeature)
		addBoolean(prefix+"hasContext", scenario.ContextFeature != "")
		addStrings(prefix+"reason", optionalString(scenario.Reason))
		addStrings(prefix+"actions", context.Actions)
		addStrings(prefix+"outcomes", context.Outcomes)
		addStrings(prefix+"functions", context.Functions)
		addStrings(prefix+"gaps", context.Gaps)
		observed, wanted := []string{}, []string{}
		if scenario.Supported {
			observed, wanted = []string{"stuck"}, []string{"ready"}
		}
		addStrings(prefix+"observed", observed)
		addStrings(prefix+"expected", wanted)
		if scenario.Accepted != nil {
			addStrings(prefix+"selection", scenario.Accepted.Selection)
			addStrings(prefix+"symptoms", scenario.Accepted.Symptoms)
			addStrings(prefix+"retainedFunctions", scenario.Accepted.Functions)
		}
	}
	if len(pins) != len(expected) {
		t.Fatalf("got %d lifecycle pins, want %d", len(pins), len(expected))
	}
	for _, pin := range expected {
		if pin.boolean != nil {
			if pins[pin.name] != fmt.Sprint(*pin.boolean) {
				t.Errorf("%s got %q want %t", pin.name, pins[pin.name], *pin.boolean)
			}
		} else {
			uc06AssertStrings(t, pins, pin.name, pin.strings)
		}
	}
}

func optionalString(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}
