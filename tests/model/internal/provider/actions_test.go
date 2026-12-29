package provider

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func manifestRows(t *testing.T) []Binding {
	t.Helper()
	b, err := os.ReadFile("../../../../.opensysml-go.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	var rows []Binding
	if err := json.Unmarshal(manifest["actionBindings"], &rows); err != nil || len(rows) == 0 {
		t.Fatal("missing action bindings", err)
	}
	return rows
}
func TestUC02StateEntry(t *testing.T) {
	occurrence := []any{"SysengSystem__Syseng", "SysengSystem__Syseng__broker", "SysengBrokerArchitecture__LocalBroker__planning"}
	site := map[string]any{"graph": "SysengDesignAndPlanning::Planning::planningRequest::lifecycle", "location": []any{"vertices", 2.0, "entry", 0.0, "body", 0.0, "body", "graph", "nodes", 1.0}, "scope": "SysengUC02Evaluation::PlanningCallEvaluation::evaluating::evaluate::run"}
	want := map[[3]string]bool{
		{"SysengUC02Evaluation__PlanningCallEvaluation__evaluating___400__evaluate__run", "TableLifecyclePlanningRequest", "(*execution).perform"}: true,
		{"SysengUC02Workflow__GenerateImplementationPlanWorkflow", "TableWorkflowGenerateImplementationPlanWorkflow", "(*execution).invoke"}:       true,
	}
	got := map[[3]string]bool{}
	for _, row := range manifestRows(t) {
		if !reflect.DeepEqual(row["occurrence"], occurrence) || row["route"] != "SysengDesignAndPlanning__Planning__planningRequest__lifecycle" || !reflect.DeepEqual(row["site"], site) {
			continue
		}
		target := row["target"].(map[string]any)
		if row["kind"] != "interpreted" || target["package"] != "github.com/rabii-chaarani/syseng/src/Syseng/modelruntime" {
			t.Fatal(row)
		}
		got[[3]string{row["model"].(string), row["table"].(map[string]any)["symbol"].(string), target["symbol"].(string)}] = true
	}
	if !maps.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestPinnedExecutionSites(t *testing.T) {
	data, err := os.ReadFile("testdata/dispatch.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Fields(string(data))
	var sites []string
	suffixes := map[string]bool{}
	for _, row := range manifestRows(t) {
		if row["kind"].(string) == "provider-dispatch" {
			sites = append(sites, row["site"].(map[string]any)["scope"].(string))
			if row["target"].(map[string]any)["symbol"] != "(*execution).callProvider" {
				t.Fatal(row)
			}
		}
		if suffix, ok := strings.CutPrefix(row["model"].(string), "SysengUC01Simulation__RunEarlySimulation"); ok {
			suffixes[suffix] = true
		}
	}
	slices.Sort(sites)
	if len(want) != 26 || !slices.Equal(want, sites) || len(slices.Compact(sites)) != 26 {
		t.Fatal(sites)
	}
	if !maps.Equal(suffixes, map[string]bool{"": true, "__executeRequestedSimulation": true, "__reportScenario": true, "__clearPrevious": true}) {
		t.Fatal(suffixes)
	}
}

func TestMachineEntryOrder(t *testing.T) {
	behavior := func(name string) []any {
		graph := map[string]any{"initial": 0, "nodes": []any{map[string]any{"id": 0, "kind": "action usage", "scope": name}}}
		return []any{map[string]any{"body": []any{map[string]any{"kind": "block", "body": map[string]any{"graph": graph}}}}}
	}
	data, err := json.Marshal(map[string]any{"machine": 0, "initial": 1, "vertices": []any{
		map[string]any{"id": 0, "entry": behavior("rootEntry"), "do": behavior("inactiveRootDo")},
		map[string]any{"id": 1, "entry": behavior("initialEntry")},
		map[string]any{"id": 2, "entry": behavior("unreachableEntry")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "-c", `import json,sys
from go_compiler_action_bindings import machine_sites
print(json.dumps([node["scope"] for _,node in machine_sites(json.load(sys.stdin))]))`)
	cmd.Dir = "../../../../planning"
	cmd.Stdin = bytes.NewReader(data)
	result, err := cmd.CombinedOutput()
	var scopes []string
	if err != nil || json.Unmarshal(result, &scopes) != nil || !slices.Equal(scopes, []string{"rootEntry", "initialEntry"}) {
		t.Fatalf("%v %s", err, result)
	}
}
