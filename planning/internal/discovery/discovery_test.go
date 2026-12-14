package discovery

import (
	"encoding/json"
	"reflect"
	"strings"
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
	byID := make(map[string]Obligation, len(got))
	for _, obligation := range got {
		byID[obligation.ID] = obligation
	}
	first := byID["Behavior.VC-UC02-01"]
	if first.Parent != "Planning.UC02" || first.Owner != "Syseng.broker.planning" ||
		!reflect.DeepEqual(first.Cases, []string{"VC-UC02-01"}) || first.Unresolved != "" {
		t.Fatalf("case obligation = %#v", first)
	}
	if !strings.Contains(first.Outcome, "ModelCaseOne") || !strings.Contains(first.Outcome, "CaseOneProcedure") ||
		!strings.Contains(first.Outcome, "R-UC02-01") {
		t.Fatalf("case outcome omits its model-backed acceptance references: %q", first.Outcome)
	}
	aggregate := byID["Behavior.Aggregate.Planning.UC02"]
	wantCases := []string{"VC-UC02-01", "VC-UC02-02"}
	wantPrerequisites := []string{"Behavior.VC-UC02-01.green", "Behavior.VC-UC02-02.green"}
	if !reflect.DeepEqual(aggregate.Cases, wantCases) || !reflect.DeepEqual(aggregate.Prerequisites, wantPrerequisites) {
		t.Fatalf("aggregate = %#v", aggregate)
	}
}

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

func TestDiscoverFlagsIncompleteVerificationRecord(t *testing.T) {
	manifest := discoveryManifest(t, map[string]any{
		"id": "VC-UC02-01", "model": "ModelCaseOne", "owner": []string{"Syseng", "broker", "planning"},
		"path": []string{"tests", "UC02", "case_one_test.go"}, "procedure": "", "requirements": []string{"R-UC02-01"},
		"goTestPassed": true,
	})
	got, err := Discover([]Task{{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}}}, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Unresolved == "" || got[0].Owner != "Syseng.broker.planning" {
		t.Fatalf("incomplete verification record = %#v", got)
	}
}

func TestDiscoverFlagsCasesSharingOneGeneratedTestPath(t *testing.T) {
	sharedPath := []string{"tests", "UC02", "shared_test.go"}
	manifest := discoveryManifest(t,
		map[string]any{
			"id": "VC-UC02-01", "model": "ModelCaseOne", "owner": []string{"Syseng", "broker", "planning"},
			"path": sharedPath, "procedure": "CaseOneProcedure", "requirements": []string{"R-UC02-01"}, "goTestPassed": true,
		},
		map[string]any{
			"id": "VC-UC02-02", "model": "ModelCaseTwo", "owner": []string{"Syseng", "broker", "planning"},
			"path": sharedPath, "procedure": "CaseTwoProcedure", "requirements": []string{"R-UC02-02"}, "goTestPassed": true,
		},
	)
	got, err := Discover([]Task{{
		ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01", "VC-UC02-02"},
	}}, manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, obligation := range got {
		if obligation.Unresolved == "" {
			t.Errorf("%s should be unresolved because its test path is shared: %#v", obligation.ID, obligation)
			continue
		}
		if strings.HasPrefix(obligation.ID, "Behavior.Aggregate.") {
			if !strings.Contains(obligation.Unresolved, "aggregate contains unresolved case") {
				t.Errorf("aggregate should carry its unresolved child status: %#v", obligation)
			}
		} else if !strings.Contains(obligation.Unresolved, "share one generated test path") {
			t.Errorf("%s should report its shared test path: %#v", obligation.ID, obligation)
		}
	}
}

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
	for _, obligation := range got {
		if obligation.ID == "Behavior.VC-UC02-01" {
			want := []string{"DesignControl.UC01", "Behavior.VC-UC01-01.green"}
			if !reflect.DeepEqual(obligation.Prerequisites, want) {
				t.Fatalf("prerequisites = %v, want %v", obligation.Prerequisites, want)
			}
			return
		}
	}
	t.Fatal("missing Planning.UC02 behavior obligation")
}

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

func TestDiscoverWithoutManifestReturnsUnresolvedObligations(t *testing.T) {
	got, err := Discover([]Task{{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Unresolved == "" || !strings.Contains(got[0].Unresolved, "no model revision") {
		t.Fatalf("missing manifest did not block discovery: %#v", got)
	}
}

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

func TestDiscoverRejectsMalformedManifest(t *testing.T) {
	if _, err := Discover(nil, []byte(`{"model":`)); err == nil {
		t.Fatal("Discover accepted malformed manifest")
	}
}

func discoveryManifest(t *testing.T, verification ...map[string]any) []byte {
	t.Helper()
	files := make(map[string]string, len(verification))
	for _, record := range verification {
		if path, ok := record["path"].([]string); ok {
			files[strings.Join(path, "/")] = strings.Repeat("a", 64)
		}
	}
	data, err := json.Marshal(map[string]any{
		"model":        "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		"nativeReplay": true,
		"files":        files,
		"verification": verification,
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func verificationFixture(id, model, procedure, path, requirement string) map[string]any {
	return map[string]any{
		"id": id, "model": model, "owner": []string{"Syseng", "broker", "planning"},
		"path": strings.Split(path, "/"), "procedure": procedure, "requirements": []string{requirement}, "goTestPassed": true,
	}
}

func obligationIDs(obligations []Obligation) []string {
	ids := make([]string, len(obligations))
	for index, obligation := range obligations {
		ids[index] = obligation.ID
	}
	return ids
}
