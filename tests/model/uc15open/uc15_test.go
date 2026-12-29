package uc15open

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const gatewayData = "testdata/UC15/"

var gatewayInputs = []string{"../../model/architecture/system.sysml", "../../model/needs", "../../model/use_cases/UC15.sysml", "../../model/behaviour/workflows/UC15"}

type operation struct {
	Name, Attempt, Branch, Reply string
	Effects                      []string
}

func operations(t *testing.T, file string, n int) []operation {
	t.Helper()
	var ops []operation
	if err := json.Unmarshal([]byte(solver.Read(t, gatewayData+file)), &ops); err != nil || len(ops) != n {
		t.Fatalf("expected %d cases: %v", n, err)
	}
	return ops
}

func TestUC15Workflow(t *testing.T) {
	ops := operations(t, "workflow.json", 23)
	flags := []string{"-trace"}
	expected := map[string]operation{}
	for _, op := range ops {
		subject := "UC15Trace::" + op.Name
		flags = append(flags, "-action", subject)
		expected[subject] = op
	}
	r, code := solver.RunInputs(t, solver.Read(t, gatewayData+"workflow.sysml"), flags, gatewayInputs)
	for _, c := range solver.RequireChecks(t, r, code, len(ops)) {
		op, ok := expected[c.Subject]
		if !ok {
			t.Fatalf("unexpected or repeated %s", c.Subject)
		}
		delete(expected, c.Subject)
		t.Run(op.Name, func(t *testing.T) {
			pins := solver.Pins(c)
			if pins["reply"] != strconv.Quote(op.Attempt) || pins["verdict"] != strconv.Quote(op.Reply) {
				t.Errorf("incorrect reply %s or verdict %s", pins["reply"], pins["verdict"])
			}
			var got any
			if err := json.Unmarshal([]byte(pins["observed"]), &got); err != nil {
				t.Fatal(err)
			}
			switch v := got.(type) {
			case nil:
				got = []any{}
			case string:
				got = []any{v}
			}
			expected := make([]any, len(op.Effects))
			for i, e := range op.Effects {
				expected[i] = e
			}
			if !reflect.DeepEqual(got, expected) {
				t.Errorf("effects %v want %v", got, expected)
			}
			op.verifyActions(t, c, false)
		})
	}
}

func (op operation) verifyActions(t *testing.T, c solver.Check, life bool) {
	t.Helper()
	actions := map[string]string{"effect produced": "produceEffect", "stale pass": "suppressStaleEffect", "independent denial": "denyEffect"}
	want := []string{"identifyAttempt", op.Branch}
	if life {
		want = append(want, "reply")
	}
	process := life && op.Branch == "issuePass"
	if process {
		want = append(want, "process")
	}
	for _, effect := range op.Effects {
		want = append(want, "assessEffect", actions[effect], "recordOutcome")
	}
	if process {
		want = append(want, "finish")
	}
	var got []string
	for _, line := range c.Lines {
		n := 1
		if life {
			n = -1
		}
		for _, m := range solver.Token.FindAllStringSubmatch(line, n) {
			switch m[1] {
			case "identifyAttempt", "issuePass", "reportMissingWorkflow", "reportMissingTool", "reportRequiredTool", "reportRequiredStep", "assessEffect", "recordOutcome", "produceEffect", "suppressStaleEffect", "denyEffect":
				got = append(got, m[1])
			case "reply", "process", "finish":
				if life {
					got = append(got, m[1])
				}
			}
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("got actions %v want %v", got, want)
	}
}

func TestUC15Lifecycle(t *testing.T) {
	inputs := append(gatewayInputs, "../../model/behaviour/state_machines/UC15", "../../model/requirements/UC15_requirements.sysml", "../../model/verification/UC15_verification.sysml")
	flags := []string{"-trace", "-schedule", "declared", "-state", "UC15StateTrace::Invocation", "-advance", "2"}
	move := regexp.MustCompile(`transition: (\w+ -> \w+)`)
	for _, op := range operations(t, "lifecycle.json", 17) {
		t.Run(op.Name, func(t *testing.T) {
			r, code := solver.RunInputs(t, solver.Read(t, gatewayData+op.Name+".sysml"), flags, inputs)
			c := solver.RequireChecks(t, r, code, 1)[0]
			terminal := "blocked"
			if op.Branch == "issuePass" {
				terminal = "completedAfterPass"
			}
			pins := solver.Pins(c)
			if pins["state"] != terminal || pins["replyTo"] != strconv.Quote(op.Name) || pins["decision"] != strconv.Quote(op.Reply) {
				t.Errorf("unexpected state %s or decision %s for %s", pins["state"], pins["decision"], pins["replyTo"])
			}
			var effects []string
			if err := json.Unmarshal([]byte(pins["effectOutcomes"]), &effects); err != nil || !reflect.DeepEqual(effects, op.Effects) {
				t.Errorf("effects %q want %v", pins["effectOutcomes"], op.Effects)
			}
			trace := strings.Join(c.Lines, "\n")
			moves := move.FindAllStringSubmatch(trace, -1)
			leave := strings.Index(trace, "leave action node: state behavior evaluate")
			if strings.Count(trace, "enter: evaluating (entry action)") != 1 || len(moves) != 1 || moves[0][1] != "evaluating -> "+terminal || leave < 0 || leave >= strings.Index(trace, "transition: evaluating") || strings.Contains(trace, "choice step") {
				t.Fatalf("invalid lifecycle, transitions %v", moves)
			}
			op.verifyActions(t, c, true)
		})
	}
}
