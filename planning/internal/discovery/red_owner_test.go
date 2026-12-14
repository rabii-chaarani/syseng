package discovery

import (
	"strings"
	"testing"
)

func TestDiscoverRejectsMultipleGreenOwnersForOneCase(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/case_one_test.go", "R-UC02-01"),
	)
	tasks := []Task{
		{ID: "Planning.First", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}},
		{ID: "Planning.Second", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}},
	}
	if _, err := Discover(tasks, manifest); err == nil || !strings.Contains(err.Error(), "multiple Green owners") {
		t.Fatalf("Discover error = %v, want multiple Green owners", err)
	}
}

func TestDiscoverIgnoresRedTaskReferences(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/case_one_test.go", "R-UC02-01"),
	)
	got, err := Discover([]Task{{ID: "Planning.UC02.red", Phase: "red", Group: "Planning", Cases: []string{"VC-UC02-01"}}}, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("Red task generated behavior obligations: %#v", got)
	}
}
