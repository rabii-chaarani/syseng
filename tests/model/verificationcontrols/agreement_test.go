package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestUC01Agreements(t *testing.T) {
	var cases []struct {
		Name string
		Pins map[string]any
	}
	if err := json.Unmarshal([]byte(solver.Read(t, "testdata/agreement.json")), &cases); err != nil || len(cases) != 30 {
		t.Fatalf("cases %d: %v", len(cases), err)
	}
	flags := []string{"-trace"}
	for _, c := range cases {
		flags = append(flags, "-action", "UC01Fixture::"+c.Name)
	}
	source := solver.Read(t, "testdata/agreement.sysml.txt") + "}\n"
	results := checked(t, source, flags, []string{"UC01_workflow_fixtures.sysml"}, len(cases))
	byName := map[string]check{}
	for _, r := range results {
		if _, ok := byName[r.Subject]; ok {
			t.Fatalf("repeated %s", r.Subject)
		}
		byName[r.Subject] = r
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			r, ok := byName["UC01Fixture::"+c.Name]
			if !ok {
				t.Fatal("missing scenario")
			}
			pins := solver.Pins(r)
			for k, want := range c.Pins {
				raw, ok := pins[k]
				var got any
				if json.Unmarshal([]byte(raw), &got) != nil {
					got = raw
				}
				if !ok || !reflect.DeepEqual(got, want) {
					t.Errorf("%s got %v want %v", k, got, want)
				}
			}
			terms := c.Pins["agreementTerms"].([]any)
			assertAgreementActions(t, r.Lines, len(terms) != 0, c.Pins["withheld"] == true)
		})
	}
}

func assertAgreementActions(t *testing.T, lines []string, records, withheld bool) {
	t.Helper()
	vote := "recordApproval"
	if withheld {
		vote = "recordWithholding"
	}
	order := []string{"reviewExactDraft", "runApplicableChecks", "issueOffer", vote, "captureScenarioAgreement", "recordAgreement", "recordApprovalResult"}
	count := 0
	for _, line := range lines {
		if strings.Contains(line, "choice step") {
			t.Fatal("ambiguous choice")
		}
		if !strings.HasPrefix(line, "[trace] step ") {
			continue
		}
		for _, m := range actionToken.FindAllStringSubmatch(line, -1) {
			switch m[1] {
			case "launchScenario", "admitExecution":
				t.Fatal("used agreement as execution authority")
			case "recordAgreement":
				count++
			}
			if len(order) > 0 && m[1] == order[0] {
				order = order[1:]
			}
		}
	}
	if records && (count != 1 || len(order) != 0) || !records && count != 0 {
		t.Fatalf("recorded %d agreements, remaining actions %v", count, order)
	}
}

var transition = regexp.MustCompile(`^\[trace\] transition: (\w+ -> \w+)`)

func TestUC01AgreementLifecycle(t *testing.T) {
	var want struct {
		Flags, Moves []string
		Observations [][2]string
		Selections   int
	}
	if err := json.Unmarshal([]byte(solver.Read(t, "testdata/lifecycle.json")), &want); err != nil {
		t.Fatal(err)
	}
	if len(want.Moves) != 34 || len(want.Observations) != 55 || want.Selections != 16 {
		t.Fatal("incomplete agreement lifecycle controls")
	}
	_, body, _ := strings.Cut(solver.Read(t, "testdata/agreement.sysml.txt"), "\n")
	source := strings.Replace(solver.Read(t, "testdata/UC01_lifecycle.sysml.tmpl"), "[[agreement]]", body, 1)
	r, code := solver.RunInputs(t, source, want.Flags, agreementInputs(t))
	c := solver.RequireChecks(t, r, code, 1)[0]
	pins := solver.Pins(c)
	for _, pair := range want.Observations {
		if pins[pair[0]] != "true" {
			t.Errorf("unexpected response or retained evidence for %s", pair[1])
		}
	}
	var moves []string
	counts := map[string]int{}
	for _, line := range c.Lines {
		if strings.Contains(line, "consumed by no transition") || strings.Contains(line, "choice step") {
			t.Fatal(line)
		}
		if m := transition.FindStringSubmatch(line); m != nil {
			moves = append(moves, m[1])
		}
		if m := actionToken.FindStringSubmatch(line); m != nil {
			counts[m[1]]++
		}
	}
	if !slices.Equal(moves, want.Moves) {
		t.Errorf("moves %v want %v", moves, want.Moves)
	}
	for k, n := range map[string]int{"selectScenario": want.Selections, "admitExecution": 6, "launchScenario": 5} {
		if counts[k] != n {
			t.Errorf("%s got %d want %d", k, counts[k], n)
		}
	}
}
