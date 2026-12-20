package discovery

import (
	"reflect"
	"testing"
)

func TestDiscoverBuildsCaseAndAggregateObligations(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelCaseOne", "CaseOneProcedure", "tests/UC02/case_one_test.go", "R-UC02-01"),
		verificationFixture("VC-UC02-02", "ModelCaseTwo", "CaseTwoProcedure", "tests/UC02/case_two_test.go", "R-UC02-02"),
	)
	tasks := []Task{
		{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01", "VC-UC02-02"}},
	}

	got, err := Discover(tasks, manifest)
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{
		"Behavior.Aggregate.Planning.UC02",
		"Behavior.VC-UC02-01",
		"Behavior.VC-UC02-02",
	}
	if gotIDs := obligationIDs(got); !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Fatalf("obligation IDs = %v, want %v", gotIDs, wantIDs)
	}
	assertModelCase(t, findObligation(t, got, "Behavior.VC-UC02-01"))
	assertCaseAggregate(t, findObligation(t, got, "Behavior.Aggregate.Planning.UC02"))
}
