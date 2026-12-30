package verificationcontrols

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

const designData = "testdata/UC01/"

var designFixtures = []string{"UC01_workflow_fixtures.sysml"}

type designTrace struct {
	pins  map[string]string
	steps []string
}

func TestUC01Workflow(t *testing.T) {
	var cases []struct {
		Name, Request string
		Pins          map[string]any
		Order         []string
	}
	if err := json.Unmarshal([]byte(solver.Read(t, designData+"workflow.json")), &cases); err != nil || len(cases) != 94 {
		t.Fatalf("invalid workflow cases: %v", err)
	}
	flags := []string{"-trace"}
	review := solver.Read(t, designData+"review.sysml.tmpl")
	var replacements []string
	for _, c := range cases {
		flags = append(flags, "-action", "UC01Fixture::"+c.Name)
		if c.Request != "" {
			replacements = append(replacements, "[[case "+c.Name+"]]", strings.NewReplacer("[[name]]", c.Name, "[[request]]", c.Request).Replace(review))
		}
	}
	body := strings.NewReplacer(replacements...).Replace(solver.Read(t, designData+"workflow.sysml.tmpl"))
	results := checked(t, body+"}\n", flags, designFixtures, len(cases))
	observed := map[string]designTrace{}
	for _, r := range results {
		name := strings.TrimPrefix(r.Subject, "UC01Fixture::")
		if _, ok := observed[name]; ok {
			t.Fatalf("repeated %s", name)
		}
		var steps []string
		for _, line := range r.Lines {
			if strings.Contains(line, "choice step") {
				t.Fatalf("%s executed ambiguous choice", name)
			}
			if strings.HasPrefix(line, "[trace] step ") {
				for _, m := range solver.Token.FindAllStringSubmatch(line, -1) {
					steps = append(steps, m[1])
				}
			}
		}
		observed[name] = designTrace{solver.Pins(r), steps}
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			trace, ok := observed[c.Name]
			if !ok {
				t.Fatal("missing trace")
			}
			for name, want := range c.Pins {
				raw, ok := trace.pins[name]
				var got any
				if json.Unmarshal([]byte(raw), &got) != nil {
					got = raw
				}
				if !ok || !reflect.DeepEqual(got, want) {
					t.Errorf("%s expected %v, got %v (%s)", name, want, got, trace.pins["reason"])
				}
			}
			trace.checkActions(t, c.Name, c.Order)
		})
	}
	if t.Failed() {
		return
	}
	t.Run("requirements", func(t *testing.T) { checkDesignEvidence(t, observed) })
	t.Run("lifecycle", func(t *testing.T) { checkDesignLifecycle(t, body, observed) })
}

func (tr designTrace) checkActions(t *testing.T, name string, order []string) {
	steps := tr.steps
	for _, action := range order {
		i := slices.Index(steps, action)
		if i < 0 {
			t.Fatalf("lacks ordered actions %v", order)
		}
		steps = steps[i+1:]
	}
	steps = tr.steps
	if name == "reopenedStandaloneComplete" {
		steps = steps[slices.Index(steps, "identifyEarlierApproval"):]
	}
	for _, action := range steps {
		if name == "reopenedStandaloneComplete" || strings.HasPrefix(name, "standalone") {
			if action == "inspectChange" || action == "applyEdit" || action == "reportDenial" {
				t.Errorf("entered model edit path at %s", action)
			}
		}
		switch name {
		case "replyMissing", "agentReply", "staleReply", "staleWithhold", "choiceMissing", "inputForged", "finalOnly":
			if action == "respond" || action == "issueFinalOffer" {
				t.Errorf("ineligible path continued into %s", action)
			}
		case "earlyAgentRequest":
			if action == "runScenario" {
				t.Error("agent started simulation")
			}
		}
	}
}

func designString(t *testing.T, raw string) string {
	t.Helper()
	var text *string
	if err := json.Unmarshal([]byte(raw), &text); err != nil || text == nil {
		t.Fatalf("invalid design string %q", raw)
	}
	return strconv.Quote(*text)
}

func checkDesignLifecycle(t *testing.T, body string, observed map[string]designTrace) {
	var cases []struct{ Name, State string }
	if err := json.Unmarshal([]byte(solver.Read(t, designData+"states.json")), &cases); err != nil || len(cases) != 16 {
		t.Fatalf("invalid states %v", err)
	}
	flags := []string{"-trace", "-schedule", "declared"}
	var moves []string
	want := map[string]string{"finalOfferId": designString(t, observed["reopenedAndReapproved"].pins["finalOfferId"])}
	for _, c := range cases {
		flags = append(flags, "-instantiate", "UC01Fixture::"+c.Name+"Invocation")
		moves = append(moves, "awaitingSubmission -> evaluating", "evaluating -> "+c.State)
		pins := observed[c.Name].pins
		want[c.Name+"_outcome"] = pins["decision"]
		want[c.Name+"_reason"] = designString(t, pins["reason"])
		var approvals []string
		if err := json.Unmarshal([]byte(pins["approvalKeys"]), &approvals); err != nil {
			t.Fatal(err)
		}
		want[c.Name+"_approvedCount"] = strconv.Itoa(len(approvals))
		switch c.Name {
		case "standaloneOffered", "standaloneWithheld", "standaloneStalePrior":
			want[c.Name+"_revision"] = `"fp-needsR1"`
		case "standaloneRevised":
			want[c.Name+"_revision"] = `"fp-needsR2"`
		}
	}
	flags = append(flags, "-action", "UC01Fixture::submitLifecycleRequests", "-advance", "2")
	result := checked(t, body+solver.Read(t, designData+"lifecycle.sysml.txt"), flags, designFixtures, 1)[0]
	var got []string
	ignored := 0
	for _, line := range result.Lines {
		if move, ok := strings.CutPrefix(line, "[trace] transition: "); ok {
			m, _, _ := strings.Cut(move, " (event:")
			got = append(got, m)
		}
		if strings.Contains(line, "choice step") {
			t.Fatal("ambiguous choice")
		}
		if strings.Contains(line, "UC01DesignRequest was consumed by no transition") {
			ignored++
		}
	}
	if !slices.Equal(got, moves) || ignored != 3 {
		t.Errorf("moves %v want %v, ignored %d", got, moves, ignored)
	}
	if pins := solver.Pins(result); !reflect.DeepEqual(pins, want) {
		t.Errorf("retained %v want %v", pins, want)
	}
}
