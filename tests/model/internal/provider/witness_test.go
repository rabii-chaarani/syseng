package provider

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestSaveWitness(t *testing.T) {
	source := "\t" + binder + "\n\t\tfunc() {\n\t\t\tproviderCalls++\n\t\t}\n"
	pass := fmt.Sprintf(`{"Package":%q,"Test":%q,"Action":"pass"}`, module+save.pkg, save.test)
	line := module + save.owner + ":3.4,4.3 1 1\n"
	profile := "mode: count\n" + line
	if err := saveObservation(pass, profile, source); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]string{
		"zero":          strings.Replace(profile, "1 1\n", "1 0\n", 1),
		"twice":         strings.Replace(profile, "1 1\n", "1 2\n", 1),
		"exclusive end": strings.Replace(profile, "3.4,4.3", "2.2,3.4", 1),
		"overlap":       profile + line,
		"mode":          strings.Replace(profile, "count", "set", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if saveObservation(pass, bad, source) == nil {
				t.Fatal("accepted invalid coverage")
			}
		})
	}
	for name, pair := range map[string][2]string{
		"lowercase":    {strings.Replace(pass, "Package", "package", 1), source},
		"alternate":    {strings.Replace(pass, save.test, "TestAlternateRoute", 1), source},
		"shape":        {pass, strings.Replace(source, "providerCalls++", "unrelated()", 1)},
		"duplicate":    {pass + "\n" + pass, source},
		"registration": {pass, source + source},
	} {
		t.Run(name, func(t *testing.T) {
			if saveObservation(pair[0], profile, pair[1]) == nil {
				t.Fatal("accepted invalid callback")
			}
		})
	}
}

func TestScenarioWitness(t *testing.T) {
	sites := scenario.sites
	pass := fmt.Sprintf(`{"Action":"pass","Package":%q,"Test":%q}`, module+scenario.pkg, scenario.test)
	trace := func(s []string) string {
		b, _ := json.Marshal(s)
		msg, _ := json.Marshal("    admitted_scenario_test.go:100: " + marker + string(b))
		return fmt.Sprintf("\n"+`{"Action":"output","Package":%q,"Test":%q,"Output":%s}`, module+scenario.pkg, scenario.test, msg)
	}
	reversed := slices.Clone(sites)
	slices.Reverse(reversed)
	output := trace(sites)
	if err := scenarioObservation(pass + output); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]string{
		"lowercase":   pass + strings.Replace(output, "Output", "output", 1),
		"null output": pass + output + "\n" + strings.Replace(strings.TrimSuffix(pass, "}"), "pass", "output", 1) + `,"Output":null}`,
		"partial":     pass + trace(sites[:4]), "reversed": pass + trace(reversed), "missing": pass,
		"duplicate": pass + output + output, "foreign": pass + strings.Replace(output, module+scenario.pkg, "another-package", 1),
		"invalid": "not-json", "nonobject": pass + output + "\nnull",
	} {
		t.Run(name, func(t *testing.T) {
			if scenarioObservation(bad) == nil {
				t.Fatal("accepted unproved witness")
			}
		})
	}
}

func TestDispatchRows(t *testing.T) {
	for _, spec := range []witness{save, scenario} {
		var rows []Binding
		for _, s := range spec.sites {
			rows = append(rows, Binding{"kind": "provider-dispatch", "site": map[string]any{"scope": s}})
		}
		if err := spec.check(rows); err != nil {
			t.Fatal(err)
		}
		if spec.check(rows[:len(rows)-1]) == nil || spec.check(append(rows, rows[0])) == nil {
			t.Fatal("accepted missing or duplicate site", spec.test)
		}
	}
}

func TestOwnerCallbacks(t *testing.T) {
	root := "../../../.."
	data, err := os.ReadFile(root + "/.opensysml-go.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct{ ActionBindings []Binding }
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	goTool := os.Getenv("GO")
	if goTool == "" {
		goTool = "go"
	}
	var sites []string
	for _, owner := range []string{"UC02", "UC08"} {
		found, err := Verify(t.Context(), root, goTool, owner, manifest.ActionBindings)
		if err != nil {
			t.Fatal(err)
		}
		sites = append(sites, found...)
	}
	if !slices.Equal(sites, []string{"SysengUC02Save::SaveAndReturn::saveCandidate",
		"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel",
		"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection",
		"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs",
		"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour",
		"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario"}) {
		t.Fatal(sites)
	}
}
