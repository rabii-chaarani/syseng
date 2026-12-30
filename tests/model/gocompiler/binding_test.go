package gocompiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	bindingModel = "76373458a3dc008d611fbe2759c23c0aeb9221a3e33438c53d1f54bacfab9d63"
	planning     = "src/Syseng/broker/planning/"
	table        = planning + "lifecycle/lifecycle_planning_request.gen.go"
	runtimeRun   = "src/Syseng/modelruntime/run.go"
)

type publication struct {
	root, goTool string
	manifest     map[string]any
	sources      map[string]string
	rows         []map[string]any
	files        map[string]string
}

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func encode(t *testing.T, v any) string {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}

func newPublication(t *testing.T) *publication {
	t.Helper()
	root := t.TempDir()
	g, err := exec.LookPath(tool("GO", "go"))
	if err != nil {
		t.Fatal(err)
	}
	g, err = filepath.Abs(g)
	if err != nil {
		t.Fatal(err)
	}
	g, err = filepath.EvalSymlinks(g)
	if err != nil {
		t.Fatal(err)
	}
	version, err := exec.Command(g, "version").Output()
	if err != nil || !strings.Contains(string(version), "go1.27.4") {
		t.Fatal("requires pinned Go 1.27.4", err, string(version))
	}
	write(t, root, "model/system_model.sysml", "package fixture;\n")
	observations := []map[string]string{{"site": "SysengUC02Save::SaveAndReturn::saveCandidate"}}
	write(t, root, "planning/go_compiler_bindings.json", encode(t, observations))
	stub := "#!/bin/sh\nprintf 'sysml v0.13.0\\n'\n"
	write(t, root, "sysml", stub)
	if err := os.Chmod(filepath.Join(root, "sysml"), 0755); err != nil {
		t.Fatal(err)
	}
	p := &publication{root: root, goTool: g, files: map[string]string{}, sources: map[string]string{}}
	if err := json.Unmarshal([]byte(read(t, "testdata/bindings.json")), &p.rows); err != nil {
		t.Fatal(err)
	}
	names := []string{table, planning + "behavior_program.gen.go", planning + "behavior_api.gen.go"}
	for _, name := range names {
		write(t, root, name, read(t, "testdata/"+filepath.Base(name)+".txt"))
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(g), "gofmt"+filepath.Ext(g)), append([]string{"-w"}, names...)...)
	cmd.Dir = root
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	for _, name := range names {
		p.sources[name] = read(t, filepath.Join(root, name))
		p.files[name] = digest(p.sources[name])
	}
	for _, path := range []string{"src/Syseng/modelruntime", "src/Syseng/modelvalue"} {
		if err := os.CopyFS(filepath.Join(root, path), os.DirFS(filepath.Join("../../..", path))); err != nil {
			t.Fatal(err)
		}
	}
	write(t, root, "src/Syseng/modelvalue/values.go", read(t, "../runtime_fixtures/before_optional_enum/values.go.txt"))
	for _, name := range []string{"go.mod", "go.sum"} {
		write(t, root, name, read(t, "../runtime_fixtures/af0_pre_sdk/"+name))
	}
	p.manifest = map[string]any{"version": 1, "model": bindingModel, "openSysML": digest(stub), "go": strings.TrimSpace(string(version)), "files": p.files, "traces": []any{}, "observationBindings": observations, "actionBindings": p.rows}
	return p
}

// Substitute the synthetic graph and observe the verifier's generator inputs.
// The real publication checks, Go parser, runtime pins and formatting run unchanged.
const bindingObserver = `import json,sys
from pathlib import Path
import go_compiler_binding_check as v
r=json.load(sys.stdin)
root,go=Path(r["root"]),Path(r["go"])
result={}
def generate(model,scope,graphs,revision,observations,*,action_bindings):
    result.update(revision=revision,observations=observations)
    action_bindings.extend(r["rows"])
    return r["sources"],[]
v.snapshot_model=lambda *a,**kw:(r["revision"],[root/"model/system_model.sysml"])
v.export_model=lambda *a,**kw:object()
v.discover=lambda *a:[]
v.export_behaviors=lambda *a:[]
v.inventory=lambda *a:object()
v.generate=generate
try:
    if r["mode"]=="parse":
        v._parse_runtime(go,root,{n:(root/n).read_bytes() for n in v.RUNTIME_FILES},Path(r["scratch"]))
    else:
        result["rows"]=v.audit_go_bindings(root,str(root/"sysml"),str(go),pr1_baseline=r["mode"]=="pr1")
except ValueError as e:
    result["error"]=str(e)
print(json.dumps(result))`

func (p *publication) audit(t *testing.T, mode, diagnostic string) {
	t.Helper()
	write(t, p.root, ".opensysml-go.json", encode(t, p.manifest))
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "-c", bindingObserver)
	cmd.Dir = "../../../planning"
	cmd.Stdin = strings.NewReader(encode(t, map[string]any{"root": p.root, "go": p.goTool, "revision": bindingModel, "rows": p.rows, "sources": p.sources, "mode": mode, "scratch": t.TempDir()}))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	b, e := cmd.Output()
	if e != nil {
		t.Fatalf("%v %s", e, stderr.String())
	}
	var result struct {
		Revision     *string
		Observations []map[string]string
		Rows         []map[string]any
		Error        string
	}
	if e := json.Unmarshal(b, &result); e != nil {
		t.Fatal(e)
	}
	if result.Revision != nil && (*result.Revision != bindingModel || !reflect.DeepEqual(result.Observations, p.manifest["observationBindings"])) {
		t.Fatal("unexpected generator inputs", result)
	}
	if diagnostic != "" {
		if !strings.Contains(result.Error, diagnostic) {
			t.Fatalf("want ValueError containing %q, got %q", diagnostic, result.Error)
		}
		return
	}
	if result.Error != "" || result.Revision == nil || len(result.Rows) != 7 || !reflect.DeepEqual(result.Rows, p.rows) {
		t.Fatal("audit mismatch", result.Error, len(result.Rows))
	}
}

func TestRegeneratedSites(t *testing.T) {
	p := newPublication(t)
	p.audit(t, "", "")
	got := map[string]bool{}
	for _, r := range p.rows {
		if r["kind"] == "provider-dispatch" {
			got[r["site"].(map[string]any)["scope"].(string)] = true
		}
	}
	want := map[string]bool{"SysengUC02Save::SaveAndReturn::saveCandidate": true}
	for _, name := range []string{"checkInputs", "checkStartBehaviour", "readModel", "resolveSelection", "runScenario"} {
		want["SysengUC08Workflow::ExerciseScenarioWorkflow::"+name] = true
	}
	if !maps.Equal(got, want) {
		t.Fatal(got)
	}
}
func TestPublicationRows(t *testing.T) {
	p := newPublication(t)
	for _, name := range []string{"replay only", "stale", "duplicate", "wrong target"} {
		t.Run(name, func(t *testing.T) {
			var rows []map[string]any
			if err := json.Unmarshal([]byte(encode(t, p.rows)), &rows); err != nil {
				t.Fatal(err)
			}
			switch name {
			case "replay only":
				rows = rows[:0]
			case "stale":
				loc := rows[0]["site"].(map[string]any)["location"].([]any)
				loc[len(loc)-1] = 9
			case "duplicate":
				rows = append(rows, rows[0])
			case "wrong target":
				rows[len(rows)-1]["target"].(map[string]any)["symbol"] = "(*execution).invoke"
			}
			p.manifest["actionBindings"] = rows
			p.audit(t, "", "action bindings")
		})
	}
}
func (p *publication) change(t *testing.T, path, from, to string) string {
	t.Helper()
	s := read(t, filepath.Join(p.root, path))
	if !strings.Contains(s, from) {
		t.Fatal("missing mutation target", from)
	}
	s = strings.ReplaceAll(s, from, to)
	write(t, p.root, path, s)
	return s
}
func TestForgedSource(t *testing.T) {
	p := newPublication(t)
	p.files[table] = digest(p.change(t, table, "TableLifecyclePlanningRequest", "TableForged"))
	p.audit(t, "", "differs from the compiler")
}
func TestLinkedSource(t *testing.T) {
	p := newPublication(t)
	path := filepath.Join(p.root, table)
	dest := filepath.Join(p.root, "copied-source.go")
	if err := os.Rename(path, dest); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dest, path); err != nil {
		t.Fatal(err)
	}
	p.audit(t, "", "link")
}
func TestRuntimeAsPublisherOutput(t *testing.T) {
	p := newPublication(t)
	p.files[runtimeRun] = digest(read(t, filepath.Join(p.root, runtimeRun)))
	p.audit(t, "", "production source set")
}
func TestRuntimeControlFlow(t *testing.T) {
	p := newPublication(t)
	p.change(t, runtimeRun, "r.program.table.SiteProviders[site]; required {", "r.program.table.SiteProviders[site]; false && required {")
	p.audit(t, "", "reviewed Go runtime fingerprint")
}
func TestPR1SourceTree(t *testing.T) {
	p := newPublication(t)
	p.audit(t, "pr1", "")
	write(t, p.root, planning+"extra.go", "package planning\n")
	p.audit(t, "pr1", "PR #1 Go source tree")
}
func TestRuntimeDispatch(t *testing.T) {
	p := newPublication(t)
	p.audit(t, "", "")
	p.change(t, "src/Syseng/modelruntime/providers.go", "callback := r.providers[site]", `callback := r.providers["wrong"]`)
	p.audit(t, "parse", "Runtime dispatch contract")
}
