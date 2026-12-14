package discovery

import (
	"reflect"
	"testing"
)

func TestProjectUsesRedScopeAndPreservesPrerequisiteOrder(t *testing.T) {
	manifest := discoveryManifest(t,
		verificationFixture("VC-UC02-01", "ModelSharedProcedure", "CheckSharedOutcome", "tests/UC02/case_one_test.go", "R-UC02-01"),
		verificationFixture("VC-UC02-02", "ModelSharedProcedure", "CheckSharedOutcome", "tests/UC02/case_two_test.go", "R-UC02-02"),
	)
	tasks := []Task{
		{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-99"}, Prerequisites: []string{"Planning.UC02.red"}},
		{ID: "Planning.SetupB", Phase: "green", Group: "Planning"},
		{ID: "Planning.UC02.red", Phase: "red", Group: "Planning", Cases: []string{"VC-UC02-01", "VC-UC02-02"}, Prerequisites: []string{"Planning.SetupB", "Planning.SetupA"}},
		{ID: "Planning.SetupA", Phase: "green", Group: "Planning"},
	}
	got, err := Project(tasks, manifest)
	if err != nil {
		t.Fatal(err)
	}
	var grouped, aggregate *Obligation
	for index := range got {
		switch got[index].ID {
		case "Behavior.VC-UC02-01":
			grouped = &got[index]
		case "Behavior.Aggregate.Planning.UC02":
			aggregate = &got[index]
		}
	}
	if grouped == nil || aggregate == nil {
		t.Fatalf("Project obligations = %#v, want grouped case and aggregate", got)
	}
	if !reflect.DeepEqual(grouped.Cases, []string{"VC-UC02-01", "VC-UC02-02"}) {
		t.Fatalf("grouped cases = %v", grouped.Cases)
	}
	wantPreconditions := []string{"Planning.SetupB", "Planning.SetupA"}
	if !reflect.DeepEqual(grouped.Prerequisites, wantPreconditions) {
		t.Fatalf("grouped prerequisites = %v, want source order %v", grouped.Prerequisites, wantPreconditions)
	}
	if !reflect.DeepEqual(aggregate.Prerequisites, []string{
		"Planning.SetupB", "Planning.SetupA", "Behavior.VC-UC02-01.green",
	}) {
		t.Fatalf("aggregate prerequisites = %v", aggregate.Prerequisites)
	}
}
func TestSameObservationGroupsCasesWithoutRequiringGreen(t *testing.T) {
	a := verificationFixture("VC-UC02-01", "same", "observe", "tests/first.go", "R-UC02-01")
	b := verificationFixture("VC-UC02-02", "same", "observe", "tests/second.go", "R-UC02-02")
	a["goTestPassed"] = false
	tasks := []Task{{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01", "VC-UC02-02"}}}
	got, err := Project(tasks, discoveryManifest(t, a, b))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || len(got[1].Cases) != 2 || got[1].Unresolved != "" {
		t.Fatalf("expected one observable behaviour and one aggregate: %+v", got)
	}
}
