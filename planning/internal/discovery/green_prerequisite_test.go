package discovery

import (
	"reflect"
	"strings"
	"testing"
)

func TestDiscoverAddsGeneratedGreenPrerequisiteForBehaviorDependency(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC01-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC01/case_one_test.go", "R-UC01-01"),
		verificationFixture("VC-UC02-01", "ModelCaseTwo", "CaseTwoProcedure", "tests/UC02/case_two_test.go", "R-UC02-02"),
	)
	tasks := []Task{
		{ID: "DesignControl.UC01", Phase: "green", Group: "DesignControl", Cases: []string{"VC-UC01-01"}},
		{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}, Prerequisites: []string{"DesignControl.UC01"}},
	}
	got, err := Discover(tasks, manifest)
	if err != nil {
		t.Fatal(err)
	}
	obligation := findObligation(t, got, "Behavior.VC-UC02-01")
	want := []string{"DesignControl.UC01", "Behavior.VC-UC01-01.green"}
	if !reflect.DeepEqual(obligation.Prerequisites, want) {
		t.Fatalf("prerequisites = %v, want %v", obligation.Prerequisites, want)
	}
}

func TestDiscoverFlagsTaskPrerequisiteCycles(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC01-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC01/case_one_test.go", "R-UC01-01"),
		verificationFixture("VC-UC02-01", "ModelCaseTwo", "CaseTwoProcedure", "tests/UC02/case_two_test.go", "R-UC02-02"),
	)
	tasks := []Task{
		{ID: "DesignControl.UC01", Phase: "green", Group: "DesignControl", Cases: []string{"VC-UC01-01"}, Prerequisites: []string{"Planning.UC02"}},
		{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}, Prerequisites: []string{"DesignControl.UC01"}},
	}
	got, err := Discover(tasks, manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, obligation := range got {
		if obligation.Unresolved == "" || !strings.Contains(obligation.Unresolved, "prerequisite cycle") {
			t.Errorf("cyclic task dependency should suspend %s: %#v", obligation.ID, obligation)
		}
	}
}
