package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"fmt"
	"maps"
	"strings"
	"testing"
	"text/template"
)

func TestUC01ScenarioInterfaces(t *testing.T) {
	fixture, err := template.New("scenario").Delims("[[", "]]").Parse(solver.Read(t, "testdata/UC01_scenarios.sysml.tmpl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, suite := range []struct {
		name  string
		count int
	}{{"interfaces", 104}, {"producer", 109}} {
		t.Run(suite.name, func(t *testing.T) {
			producer := suite.name == "producer"
			var source strings.Builder
			source.WriteString(solver.Read(t, "testdata/agreement.sysml.txt"))
			if err := fixture.Execute(&source, producer); err != nil {
				t.Fatal(err)
			}
			names := strings.Fields(solver.Read(t, "testdata/"+suite.name+".names"))
			if len(names) != suite.count {
				t.Fatalf("got %d controls want %d", len(names), suite.count)
			}
			flags := []string{"-schedule", "declared", "-instantiate", "UC01Fixture::reviewOccurrence", "-instantiate", "UC01Fixture::replacementOccurrence", "-instantiate", "UC01Fixture::sameRevisionOccurrence", "-action", "UC01Fixture::checkScenarioInterfaces", "-advance", "4"}
			if producer {
				flags = append([]string{"-trace"}, flags...)
			}
			c := checked(t, source.String(), flags, []string{"UC01_workflow_fixtures.sysml"}, 1)[0]
			pins := solver.Pins(c)
			for i, name := range names {
				t.Run(name, func(t *testing.T) {
					if pins[fmt.Sprintf("passed%d", i+1)] != "true" {
						t.Errorf("UC01 protected interface observation failed: %s", name)
					}
				})
			}
			if producer {
				checkProducer(t, c, source.String())
			}
		})
	}
}

func checkProducer(t *testing.T, c check, source string) {
	t.Helper()
	actions := map[string]bool{}
	for _, line := range c.Lines {
		if m := actionToken.FindStringSubmatch(line); m != nil {
			actions[m[1]] = true
		}
	}
	if !actions["refuseRequest"] || actions["admitExecution"] || actions["launchScenario"] || actions["observeTerminal"] {
		t.Fatal("the no-intent request must refuse before admission and simulator entry")
	}
	const subject = "UC01Fixture::producerAnalysisSubject"
	const procedure = "SysengUC01ScenarioProducerVerification::CheckProtectedScenarioAgreementProducer"
	flags := []string{"-instantiate", subject}
	want := map[string]string{}
	for _, name := range []string{"completeProducer", "missing_before", "missing_omission", "missing_staleReadback", "missing_foreignReadback", "missing_retiredReadback", "missing_withoutIntent", "missing_startObservation"} {
		call := procedure + "(observations=UC01Fixture::" + name + ")"
		flags = append(flags, "-analysis", call+" "+subject)
		want[call] = "[VerdictKind::fail]"
		if name == "completeProducer" {
			want[call] = "[VerdictKind::pass]"
		}
	}
	got := map[string]string{}
	for _, r := range checked(t, source, flags, []string{"UC01_workflow_fixtures.sysml"}, len(want)) {
		for _, p := range r.Values {
			if p.Name == "verdict" {
				if _, ok := got[r.Subject]; ok {
					t.Fatalf("duplicate verdict for %s", r.Subject)
				}
				got[r.Subject] = p.Value
			}
		}
	}
	if !maps.Equal(got, want) {
		t.Fatalf("declared producer analysis got %v want %v", got, want)
	}
}
