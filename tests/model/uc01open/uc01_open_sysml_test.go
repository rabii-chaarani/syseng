package uc01open

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type stage9Scenario struct {
	Name string `json:"name"`
	Args string `json:"args"`
}

type stage9Case struct {
	Fixture             string           `json:"fixture"`
	FixtureDependencies []string         `json:"fixtureDependencies"`
	Subject             string           `json:"subject"`
	Scenarios           []stage9Scenario `json:"scenarios"`
}

type stage9Pin struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type stage9Check struct {
	Status string      `json:"status"`
	Values []stage9Pin `json:"values"`
}

type stage9Report struct {
	Exit        int               `json:"exit"`
	Checks      []stage9Check     `json:"checks"`
	Diagnostics []json.RawMessage `json:"diagnostics"`
	Errors      []json.RawMessage `json:"errors"`
}

func TestUC01UseCaseStageOpenSysML(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../.."))
	manifest, err := readStage9Manifest(filepath.Join(root, "tests/model/Stage9_scenarios.json"))
	if err != nil {
		t.Fatal(err)
	}
	openSysML, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatalf("OpenSysML CLI is required for model verification: %v", err)
	}

	stageOrder := []struct {
		name, outcome string
		selected      []string
	}{
		{
			name:     "defaultOrder",
			selected: []string{"Needs", "Use cases", "Requirements and verification planning", "Behaviour, architecture and interfaces", "Completed verification cases", "Final validation"},
			outcome:  "UC01Outcome::question",
		},
		{
			name:     "chosenOrder",
			selected: []string{"Needs", "Use cases", "Design", "Final validation"},
			outcome:  "UC01Outcome::complete",
		},
		{
			name:     "misordered",
			selected: []string{"Needs", "Design", "Final validation"},
			outcome:  "UC01Outcome::blocked",
		},
	}
	for _, want := range stageOrder {
		t.Run(want.name, func(t *testing.T) {
			pins := runStage9Case(t, root, openSysML, manifest, "VC-UC01-04", "SysengUC01OrderVerificationExecution::CheckStageSequence", want.name)
			var selected []string
			if err := json.Unmarshal([]byte(pins["selected"]), &selected); err != nil {
				t.Fatalf("selected order %q is invalid: %v", pins["selected"], err)
			}
			if !slices.Equal(selected, want.selected) || pins["outcome"] != want.outcome {
				t.Fatalf("selected/outcome = %v/%q, want %v/%q", selected, pins["outcome"], want.selected, want.outcome)
			}
		})
	}

	t.Run("multipleSlicesPerPart", func(t *testing.T) {
		pins := runStage9Case(t, root, openSysML, manifest, "VC-UC01-E2E", "SysengUC01DesignVerificationExecutionCases::CheckTheCompleteDesignWorkflow", "multipleSlicesPerPart")
		if pins["decision"] != "UC01Outcome::complete" || pins["matched"] != "true" {
			t.Fatalf("decision/matched = %q/%q, want complete/true", pins["decision"], pins["matched"])
		}
	})

	t.Run("wrongOrder", func(t *testing.T) {
		const reason = "stage plans do not match the selected stage order"
		verification := runStage9Case(t, root, openSysML, manifest, "VC-UC01-E2E", "SysengUC01DesignVerificationExecutionCases::CheckTheCompleteDesignWorkflow", "wrongOrder")
		if verification["decision"] != "UC01Outcome::blocked" || jsonStringPin(t, verification, "reason") != reason || verification["matched"] != "true" {
			t.Fatalf("workflow observations = %q/%q/%q, want blocked/%q/true", verification["decision"], jsonStringPin(t, verification, "reason"), verification["matched"], reason)
		}

		fixture := filepath.Join(root, "tests/model/uc01open/wrong_order_observation.sysml")
		observed := runStage9Case(t, root, openSysML, manifest, "VC-UC01-E2E", "UC01OpenSysMLFixtures::ObserveWrongOrder", "wrongOrder", fixture)
		var working []string
		if err := json.Unmarshal([]byte(observed["workingKeys"]), &working); err != nil {
			t.Fatalf("working keys %q are invalid: %v", observed["workingKeys"], err)
		}
		if observed["outcome"] != "UC01Outcome::blocked" || jsonStringPin(t, observed, "reason") != reason || len(working) != 0 {
			t.Fatalf("direct observations = %q/%q/%v, want blocked/%q/[]", observed["outcome"], jsonStringPin(t, observed, "reason"), working, reason)
		}
	})
}

func readStage9Manifest(path string) (map[string]stage9Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var manifest map[string]stage9Case
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	return manifest, nil
}

func runStage9Case(t *testing.T, root, openSysML string, manifest map[string]stage9Case, caseID, procedure, name string, extraFixtures ...string) map[string]string {
	t.Helper()
	verification, ok := manifest[caseID]
	if !ok {
		t.Fatalf("Stage 9 manifest is missing %s", caseID)
	}
	var scenario stage9Scenario
	for _, candidate := range verification.Scenarios {
		if candidate.Name == name {
			if scenario.Name != "" {
				t.Fatalf("Stage 9 manifest repeats %s/%s", caseID, name)
			}
			scenario = candidate
		}
	}
	if scenario.Name == "" || scenario.Args == "" {
		t.Fatalf("Stage 9 manifest is missing %s/%s", caseID, name)
	}

	call := fmt.Sprintf("%s(%s) %s", procedure, scenario.Args, verification.Subject)
	args := []string{
		"-no-record-cache", "-warnings-as-errors", "-format", "json",
		"-instantiate", verification.Subject, "-analysis", call,
		filepath.Join(root, "model"),
		filepath.Join(root, "tests/model", verification.Fixture),
	}
	for _, dependency := range verification.FixtureDependencies {
		args = append(args, filepath.Join(root, "tests/model", dependency))
	}
	args = append(args, extraFixtures...)

	pins := runObservation(t, root, openSysML, name, args)
	if pins["verdict"] != "[VerdictKind::pass]" {
		t.Fatalf("OpenSysML %s verdict = %q, want pass", name, pins["verdict"])
	}
	return pins
}

func TestStandaloneAgreement(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../.."))
	args := []string{"-no-record-cache", "-warnings-as-errors", "-format", "json", "-action", "StandaloneChecks::checkAll", "model", "tests/model/uc01open/standalone_agreement.sysml"}
	pins := runObservation(t, root, "sysml", "standalone agreement", args)
	for _, name := range []string{"single", "both", "empty", "partial", "wrong", "foreign", "stale", "unauthorized", "uncertain", "duplicate"} {
		want := name == "single" || name == "both"
		if got := pins[name+"Result"]; got != fmt.Sprint(want) {
			t.Errorf("%s = %q, want %t", name, got, want)
		}
	}
}

func runObservation(t *testing.T, root, openSysML, name string, args []string) map[string]string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, openSysML, args...)
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("OpenSysML %s failed: %v\n%s", name, err, output)
	}
	var report stage9Report
	if err := json.Unmarshal(output, &report); err != nil {
		t.Fatalf("OpenSysML %s returned invalid JSON: %v\n%s", name, err, output)
	}
	if report.Exit != 0 || len(report.Checks) != 1 || len(report.Diagnostics) != 0 || len(report.Errors) != 0 {
		t.Fatalf("OpenSysML %s report exit=%d checks=%d diagnostics=%d errors=%d", name, report.Exit, len(report.Checks), len(report.Diagnostics), len(report.Errors))
	}
	check := report.Checks[0]
	if check.Status != "holds" {
		t.Fatalf("OpenSysML %s status = %q, want holds", name, check.Status)
	}
	pins := make(map[string]string, len(check.Values))
	for _, pin := range check.Values {
		if _, duplicate := pins[pin.Name]; duplicate {
			t.Fatalf("OpenSysML %s returned duplicate pin %q", name, pin.Name)
		}
		pins[pin.Name] = pin.Value
	}
	return pins
}

func jsonStringPin(t *testing.T, pins map[string]string, name string) string {
	t.Helper()
	var value string
	if err := json.Unmarshal([]byte(pins[name]), &value); err != nil {
		t.Fatalf("%s pin %q is invalid: %v", name, pins[name], err)
	}
	return value
}

func TestProjectApprovalRouting(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../.."))
	args := []string{"-no-record-cache", "-warnings-as-errors", "-format", "json", "-action", "ApprovalChecks::routes", "model", "tests/model/uc01open/project_approvals.sysml"}
	pins := runObservation(t, root, "sysml", "approval routing", args)
	for _, name := range []string{
		"humanDefault", "autoNeeds", "autoUses", "autoLater", "customOnly", "customOther", "none",
		"scenarioOnly", "noFinal", "finalOnly", "noScenario", "failed", "stale", "changed", "unknown",
		"unauthorised", "outsideScope", "missingPolicy", "incomplete", "badSelection", "reopen", "preserve",
		"shortSchedule", "noEnd", "wrongOrder", "duplicate",
		"freeze", "awaitHuman", "awaitAuto", "humanRun", "autoRun", "rejectEarly", "badAssembly",
		"badTerms", "failedRun", "staleFinal", "manualEnd", "autoEnd", "noApprovals",
		"fullSchedule", "outOfOrder", "requireOrder", "approvedOrder", "wrongInput", "staleModel",
		"planReady", "stalePlan", "noPermission", "authorised", "failedTests", "staleTests", "tested",
	} {
		if pins[name] != "true" {
			t.Errorf("%s = %q, expected true", name, pins[name])
		}
	}
}
