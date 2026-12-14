package discovery

import (
	"reflect"
	"testing"
)

func TestDiscoverFlagsMissingCasesAndPrerequisites(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/case_one_test.go", "R-UC02-01"),
	)
	tasks := []Task{{
		ID: "Planning.UC02", Phase: "green", Group: "Planning",
		Cases: []string{"VC-UC02-01", "VC-UC02-99"}, Prerequisites: []string{"Planning.Missing"},
	}}

	got, err := Discover(tasks, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d obligations, want two case obligations and one aggregate", len(got))
	}
	for _, obligation := range got {
		if obligation.Unresolved == "" {
			t.Errorf("%s should be blocked by the unresolved prerequisite/case", obligation.ID)
		}
		if !reflect.DeepEqual(obligation.Prerequisites[:1], []string{"Planning.Missing"}) {
			t.Errorf("%s lost the exact unresolved prerequisite: %v", obligation.ID, obligation.Prerequisites)
		}
	}
}
