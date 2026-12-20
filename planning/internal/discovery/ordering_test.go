package discovery

import (
	"reflect"
	"testing"
)

func TestDiscoverIsStableWhenTaskAndManifestRowsAreReordered(t *testing.T) {
	first := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/case_one_test.go", "R-UC02-01"),
		verificationFixture("VC-UC02-02", "ModelCaseTwo", "CaseTwoProcedure", "tests/UC02/case_two_test.go", "R-UC02-02"),
	)
	second := discoveryManifest(t,
		verificationFixture("VC-UC02-02", "ModelCaseTwo", "CaseTwoProcedure", "tests/UC02/case_two_test.go", "R-UC02-02"),
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/case_one_test.go", "R-UC02-01"),
	)
	left, err := Discover([]Task{{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01", "VC-UC02-02"}}}, first)
	if err != nil {
		t.Fatal(err)
	}
	right, err := Discover([]Task{{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-02", "VC-UC02-01"}}}, second)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(left, right) {
		t.Fatalf("discovery changed when input rows were reordered:\nleft:  %#v\nright: %#v", left, right)
	}
}
