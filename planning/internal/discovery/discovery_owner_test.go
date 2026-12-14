package discovery

import (
	"strings"
	"testing"
)

func TestDiscoverIgnoresPreviouslyGeneratedBehaviorTasks(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/case_one_test.go", "R-UC02-01"),
	)
	tasks := []Task{
		{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}},
		{ID: "Behavior.VC-UC02-01.red", Phase: "red", Group: "Planning"},
		{ID: "Behavior.VC-UC02-01.green", Phase: "green", Group: "Planning"},
	}
	got, err := Discover(tasks, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "Behavior.VC-UC02-01" || got[0].Parent != "Planning.UC02" {
		t.Fatalf("existing behavior rows were rediscovered: %#v", got)
	}
}

func TestDiscoverFlagsGeneratedBehaviorTaskIDCollision(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/case_one_test.go", "R-UC02-01"),
	)
	tasks := []Task{
		{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}},
		{ID: "Behavior.VC-UC02-01.red", Phase: "red", Group: "Planning"},
	}
	got, err := Discover(tasks, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !strings.Contains(got[0].Unresolved, "collides with existing task") {
		t.Fatalf("ID collision should be unresolved: %#v", got)
	}
}
