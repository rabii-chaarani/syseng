package verificationcontrols

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"
)

func TestInterfaceBoundaries(t *testing.T) {
	source := solver.Read(t, "../Stage7_interface_fixtures.sysml")
	c := checked(t, source, []string{"-action", "Stage7InterfaceFixtures::verifyBoundaries"}, nil, 1)[0]
	n := 0
	for name, value := range solver.Pins(c) {
		if strings.Contains(name, ".") {
			continue
		}
		n++
		if value != "true" {
			t.Errorf("%s got %s", name, value)
		}
	}
	if n != 15 {
		t.Errorf("got %d interface checks want 15", n)
	}
}

func TestPlanningInterfaceProjection(t *testing.T) {
	var projection planScenario
	if err := json.Unmarshal([]byte(solver.Read(t, planningData+"projection.json")), &projection); err != nil {
		t.Fatal(err)
	}
	if projection.Count != 41 || len(projection.Moves) != 8 {
		t.Fatal("incomplete planning projection")
	}
	source := strings.Replace(solver.Read(t, planningData+projection.File), "[[revisions]]", solver.Read(t, planningData+"revisions.sysml.txt"), 1)
	c := checked(t, source, projection.Flags, nil, 1)[0]
	var tokens []string
	for _, line := range c.Lines {
		if m := solver.Token.FindStringSubmatch(line); m != nil {
			tokens = append(tokens, m[1])
		}
	}
	projection.lifecycle(t, c, tokens)
}
