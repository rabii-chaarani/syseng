package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const linkedData = "testdata/UC10/"

func linkedSteps(trace string) []string {
	var steps []string
	for _, m := range actionToken.FindAllStringSubmatch(trace, -1) {
		switch m[1] {
		case "resolve", "reportMissing", "startCheck", "reportNoStart", "collect", "assess", "report", "reportAttribution", "reportInsufficient", "reportConclusive", "returnReply", "identify", "returnFailure", "acceptTarget", "evaluate", "execute", "inspectTarget", "reportUnresolved", "finish":
			steps = append(steps, m[1])
		}
	}
	return steps
}

func TestUC10Workflow(t *testing.T) {
	var scenarios []struct {
		Steps                             []string
		Check, Functions, Build, Criteria any
	}
	if err := json.Unmarshal([]byte(solver.Read(t, linkedData+"workflow.json")), &scenarios); err != nil || len(scenarios) != 14 {
		t.Fatalf("workflow expectations: %v", err)
	}
	for i, s := range scenarios {
		t.Run(fmt.Sprintf("call%d", i), func(t *testing.T) {
			source := solver.Read(t, fmt.Sprintf("%scall%d.sysml", linkedData, i))
			c := checked(t, source, []string{"-trace", "-action", "UC10Trace::exercise"}, nil, 1)[0]
			pins := solver.Pins(c)
			if pins["correct"] != "true" {
				t.Fatal("incorrect linked verification reply")
			}
			var steps []string
			for _, line := range c.Lines {
				if strings.HasPrefix(line, "[trace] step ") {
					steps = append(steps, linkedSteps(line)...)
				}
			}
			if !slices.Equal(steps, s.Steps) {
				t.Fatalf("steps %v want %v", steps, s.Steps)
			}
			if !slices.Contains(steps, "startCheck") {
				return
			}
			const prefix = "call.execute.startCheck."
			for k, want := range map[string]any{prefix + "checkId": s.Check, prefix + "functions": s.Functions, prefix + "buildId": s.Build, "call.execute.evaluate.assess.selectedCriteria": s.Criteria} {
				var got any
				if err := json.Unmarshal([]byte(pins[k]), &got); err != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("%s got %q want %v", k, pins[k], want)
				}
			}
			if x := pins["call.execute.evaluate.assess.execution"]; x == "" || x != pins["call.execute.evaluate.ended"] {
				t.Error("assessed execution differs from ended execution")
			}
		})
	}
}
