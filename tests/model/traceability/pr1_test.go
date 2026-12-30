package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPR1Scope(t *testing.T) {
	dir := t.TempDir()
	var files []string
	for _, p := range []struct{ name, pkg string }{{"verification", "SysengVerificationSample"}, {"behaviour", "SysengProductionSample"}} {
		path := filepath.Join(dir, "model", p.name, p.name+".sysml")
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("package "+p.pkg+" { }\n"), 0600); err != nil {
			t.Fatal(err)
		}
		files = append(files, path)
	}
	metadata, err := loadDisposition("../../../docs/pr1-action-binding-dispositions.json", dispositionHash)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	var graph []node
	add := func(name, kind string) string {
		id := fmt.Sprintf("action-%03d", len(ids))
		ids[name] = id
		graph = append(graph, node{"@id": id, "@type": kind, "qualifiedName": name, "declaredName": name[strings.LastIndex(name, "::")+2:], "sysx:sourceLine": 1})
		return id
	}
	const early = "SysengUC01Simulation::RunEarlySimulation"
	add(early, "ActionDefinition")
	for _, step := range []string{"clearPrevious", "executeRequestedSimulation", "reportScenario"} {
		add(early+"::"+step, "ActionUsage")
	}
	for i := range 69 {
		add(fmt.Sprintf("SysengVerificationSample::Verify%02d", i), "ActionUsage")
	}
	const scope = "SysengUC08Workflow::ExerciseScenarioWorkflow::"
	const save = "SysengUC02Save::SaveAndReturn::saveCandidate"
	callbacks := [][2]string{{"SysengUC08Exercise::CheckExercisePrerequisite", scope + "readModel"}, {"SysengUC08Exercise::ResolveScenario", scope + "resolveSelection"}, {"SysengUC08Exercise::CheckScenarioStart", scope + "checkInputs"}, {"SysengUC08Exercise::ExecuteScenario", scope + "runScenario"}, {save, save}}
	for _, c := range callbacks {
		add(c[0], "ActionUsage")
	}
	const route = "SysengProductionSample::route"
	row := func(id, kind, site string) node {
		symbol := "(*execution).invoke"
		if kind == "provider-dispatch" {
			symbol = metadata.ProviderDispatchTargetSymbol
		}
		return node{"model": id, "occurrence": []string{"SysengSystem__Syseng"}, "route": route, "kind": kind, "site": node{"graph": route, "location": []any{"nodes", 0}, "scope": site}, "table": node{"path": "src/example.go", "symbol": "TableExample"}, "target": node{"path": "src/example.go", "package": "example", "symbol": symbol}}
	}
	var rows []node
	for i := range 311 {
		rows = append(rows, row(add(fmt.Sprintf("SysengProductionSample::Action%03d", i), "ActionUsage"), "interpreted", route))
	}
	rows = append(rows, rows[:3]...)
	for _, c := range callbacks {
		rows = append(rows, row(ids[c[0]], "provider-dispatch", c[1]))
	}
	rows = append(rows, row(ids[callbacks[2][0]], "provider-dispatch", scope+"checkStartBehaviour"))
	if len(rows) != 320 || len(callbacks) != 5 {
		t.Fatal("fixture incomplete")
	}
	run := func(name string, rows []node, d *disposition, revision string, status int, want ...string) {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			a := audit{Output: &out, Graph: graph, ModelRoot: dir, Files: files, Rows: rows, Meta: d, Revision: revision}
			got, err := a.check()
			if err != nil || status != got {
				t.Fatal(got, err, out.String())
			}
			for _, s := range want {
				if !strings.Contains(out.String(), s) {
					t.Fatal(s, out.String())
				}
			}
		})
	}
	rev := metadata.ApprovedModelSha256
	run("default", rows, nil, "", 1, "4 production action(s) have no verified Go binding", "6 provider-dispatch site(s) lack concrete callback bindings")
	run("scoped", rows, metadata, rev, 0, "PR #1 BIND-2 scoped disposition: PASS", "default full product gate remains open")
	missing := append([]node{}, rows[:310]...)
	missing = append(missing, rows[311:]...)
	run("missing", missing, metadata, rev, 1, "Production action gaps differ")
	run("stale", append(rows, row("stale-action-id", "interpreted", route)), metadata, rev, 1, "stale model action ID")
	wrong := append([]node(nil), rows...)
	wrong[316] = row(ids[callbacks[0][0]], "provider-dispatch", scope+"checkInputs")
	run("callback", wrong, metadata, rev, 1, "modeled callback elements differ")
	run("revision", rows, metadata, "unapproved-model-sha", 1, "current model SHA-256 differs")
}
