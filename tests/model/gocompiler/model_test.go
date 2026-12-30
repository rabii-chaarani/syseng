package gocompiler

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func write(t *testing.T, root, path, content string) {
	t.Helper()
	if !filepath.IsLocal(path) {
		t.Fatal(path)
	}
	p := filepath.Join(root, path)
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(content), 0600); e != nil {
		t.Fatal(e)
	}
}
func tool(key, name string) string {
	if path := os.Getenv(key); path != "" {
		return path
	}
	return name
}
func fixture(t *testing.T, role string) string {
	root := t.TempDir()
	write(t, root, "fixture.sysml", strings.ReplaceAll(read(t, "testdata/fixture.sysml"), " east", " "+role))
	return root
}

const imports = `import sys,json,os,subprocess,dataclasses
from pathlib import Path
from go_compiler_model import Model,discover,export_model,resolve_connections
from go_compiler_contracts import multiplicity
from go_compiler_graphs import export_behaviors,resolve_expressions
from go_compiler_tables import component_tables,local_slots
from go_compiler_inventory import inventory
from go_compiler_emit import generate
root,sysml,subject=Path(sys.argv[1]),sys.argv[2],sys.argv[3]
sources=[root/"fixture.sysml"]
`
const discover = `graph=export_model(sysml,root,sources)
architecture=discover(graph,subject)
`
const compileModel = discover + `behaviors=export_behaviors(sysml,root,sources,graph,architecture)
compiled=inventory(graph,root,behaviors,subject)
`

func observe(t *testing.T, root, subject, call string, out any, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "-c", imports+call, root, tool("SYSML", "sysml"), subject)
	cmd.Args = append(cmd.Args, args...)
	cmd.Dir = "../../../planning"
	var diag bytes.Buffer
	cmd.Stderr = &diag
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v %s", err, diag.String())
	}
	if err := json.Unmarshal(raw, out); err != nil {
		t.Fatal(err)
	}
}

const assembly = "Fixture::Assembly"

func TestLocalSlotMultiplicity(t *testing.T) {
	var got struct {
		Rows  []map[string]any
		Kinds []string
	}
	observe(t, t.TempDir(), "Fixture::State", `r=json.load(open("../tests/model/gocompiler/testdata/slots.json"))
model=Model(r["elements"]+r["features"])
rows=local_slots(model,{"scope":subject},model.elements["definition"])
print(json.dumps(dict(rows=rows,kinds=[multiplicity(model,f) for f in r["features"]])))`, &got)
	slots := map[any]map[string]any{}
	for _, r := range got.Rows {
		slots[r["name"]] = r
	}
	if !slices.Equal(got.Kinds, []string{"sequence", "nonempty", "single"}) || slots["zeroMany"]["optional"] != true {
		t.Fatal(got)
	}
	for _, id := range []string{"requiredMany", "requiredSingle"} {
		if _, present := slots[id]["optional"]; present || slots[id] == nil {
			t.Fatal(id, got)
		}
	}
}

func TestContractsOnlyCLI(t *testing.T) {
	root := t.TempDir()
	write(t, root, "model/system.sysml", strings.NewReplacer("Fixture", "SysengSystem", "Assembly", "Syseng").Replace(read(t, "testdata/fixture.sysml")))
	output := filepath.Join(root, "output")
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "-c", `import sys,generate_go
from pathlib import Path
root=Path(sys.argv.pop(1))
snapshot=generate_go.snapshot_model
generate_go.snapshot_model=lambda path:snapshot(path,root=root)
generate_go.main()`, root, "--output", output, "--go", tool("GO", "go"), "--sysml", tool("SYSML", "sysml"))
	cmd.Dir = "../../../planning"
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%v %s", e, b)
	}
	var contracts strings.Builder
	err := filepath.WalkDir(output, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			if d.Name() != "types.gen.go" {
				t.Errorf("unexpected file %s", path)
			}
			contracts.WriteString(read(t, path))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []string{`type Delivery struct \{\s+Request\s+<-chan int64\s+Reply\s+chan<- int64`, `type DeliveryPeer struct \{\s+Request\s+chan<- int64\s+Reply\s+<-chan int64`} {
		if !regexp.MustCompile(pattern).MatchString(contracts.String()) || strings.Contains(contracts.String(), "Compute") {
			t.Fatal(contracts.String())
		}
	}
}

func TestExportDeadline(t *testing.T) {
	root := fixture(t, "east")
	var seconds []int
	observe(t, root, assembly, `from unittest.mock import patch
timeouts=[]
for inherited in json.loads(sys.argv[4]):
    with patch("go_compiler_model.subprocess.run",wraps=subprocess.run) as run:
        export_model(sysml,root,sources,inherited)
    timeouts.append(run.call_args.kwargs["timeout"])
print(json.dumps(timeouts))`, &seconds, "[true,false]")
	if !slices.Equal(seconds, []int{300, 120}) {
		t.Fatalf("inherited and direct timeouts: %v", seconds)
	}
}

func TestInheritedOccurrences(t *testing.T) {
	type endpoint struct {
		Component  []string
		Definition string
		Conjugated *bool
	}
	var results []struct {
		Components []struct {
			Path      []string
			Behaviors []struct{ Qualified string }
		}
		Links []struct{ Source, Target endpoint }
	}
	source := read(t, "testdata/fixture.sysml")
	observe(t, t.TempDir(), assembly, `observations=[]
for source in sys.argv[4:]:
    sources[0].write_text(source,encoding="utf-8")
    graph=export_model(sysml,root,sources)
    architecture=discover(graph,subject)
    observations.append(dict(components=architecture,links=resolve_connections(graph,architecture)))
print(json.dumps(observations,default=dataclasses.asdict))`, &results, source, strings.ReplaceAll(source, " east", " relocated"))
	if len(results) != 2 {
		t.Fatal("missing occurrence")
	}
	for i, role := range []string{"east", "relocated"} {
		got := results[i]
		seen := map[string]bool{}
		for _, c := range got.Components {
			if len(c.Behaviors) == 0 {
				continue
			}
			var names []string
			for _, b := range c.Behaviors {
				names = append(names, b.Qualified)
			}
			slices.Sort(names)
			if !slices.Equal(slices.Compact(names), []string{"Fixture::Worker::compute", "Fixture::Worker::job::phase"}) {
				t.Fatal(c)
			}
			seen[strings.Join(c.Path, "/")] = true
		}
		if len(seen) != 2 || !seen["Assembly/west"] || !seen["Assembly/"+role] || len(got.Links) != 1 {
			t.Fatal(seen, got.Links)
		}
		a, b := got.Links[0].Source, got.Links[0].Target
		if !slices.Equal(a.Component, []string{"Assembly", "west"}) || !slices.Equal(b.Component, []string{"Assembly", role}) || a.Definition == "" || a.Definition != b.Definition || a.Conjugated == nil || !*a.Conjugated || b.Conjugated == nil || *b.Conjugated {
			t.Fatal(a, b)
		}
	}
}

func TestExpressionIdentity(t *testing.T) {
	type site struct {
		Text, Role, Expression string
		Owner, Node            map[string]any
	}
	var got struct {
		Sites    []site
		Machines map[string]struct {
			Transitions []struct {
				Trigger struct{ SignalType string }
				Guard   struct{ ID string }
			}
		}
		IDs     []string
		Outputs map[string]string
		Traces  []struct {
			Model, Path, Symbol string
			Occurrence          []string
		}
		Path, Occurrence []string
	}
	observe(t, fixture(t, "east"), assembly, compileModel+`sites=resolve_expressions(graph,root,behaviors)
component=architecture[1]
tables,ids=component_tables(graph,compiled,behaviors,component)
outputs,traces=generate(graph,compiled,behaviors,"fixture")
print(json.dumps(dict(sites=[dict(text=s.text,role=s.role,expression=s.expression,owner=graph.elements[s.owner],node=graph.elements[s.expression]) for s in sites],
 machines=tables["machines"],ids=list(ids),outputs={"/".join(p):v for p,v in outputs.items()},
 traces=traces,path=component.path,occurrence=component.occurrence)))`, &got)
	byText := map[string]site{}
	for _, s := range got.Sites {
		byText[s.Text] = s
	}
	a, g := byText["operand + 1"], byText["enabled"]
	if a.Role != "value" || a.Owner["@type"] != "AssignmentActionUsage" || a.Node["operator"] != "+" || g.Role != "guard" || g.Owner["declaredName"] != "activate" || g.Expression == "" || !slices.Contains(got.IDs, a.Expression) {
		t.Fatal(a, g)
	}
	if len(got.Machines) != 1 {
		t.Fatal(got.Machines)
	}
	for _, state := range got.Machines {
		if len(state.Transitions) != 1 || state.Transitions[0].Trigger.SignalType != "Fixture::Request" || state.Transitions[0].Guard.ID != g.Expression {
			t.Fatal(state)
		}
	}
	owner := "src/" + strings.Join(got.Path, "/") + "/"
	if _, ok := got.Outputs[owner+"behavior.gen.go"]; ok {
		t.Error("legacy behavior file")
	}
	for file, fragments := range map[string][]string{
		"workflow/workflow_compute.gen.go": {"func RunCompute"},
		"workflow/action_compute.gen.go":   {`"calculate"`},
		"lifecycle/lifecycle_job.gen.go":   {"func NewJob", `"activate"`},
		"behavior_api.gen.go":              {"type ComputeInput = workflow.ComputeInput", "type Job = lifecycle.Job"},
	} {
		for _, frag := range fragments {
			if !strings.Contains(got.Outputs[owner+file], frag) {
				t.Error(file, frag)
			}
		}
	}
	for _, tr := range got.Traces {
		if tr.Model != a.Expression || !slices.Equal(tr.Occurrence, got.Occurrence) {
			continue
		}
		if tr.Path != owner+"internal/expressions/expressions_compute.gen.go" || !strings.Contains(got.Outputs[tr.Path], "func "+tr.Symbol+"(") {
			t.Fatal(tr)
		}
		return
	}
	t.Fatal("missing assignment trace")
}

func TestSelectedOwnerBytesWithoutWrites(t *testing.T) {
	root := t.TempDir()
	write(t, root, "fixture.sysml", read(t, "testdata/artifact.sysml"))
	var got struct {
		Outputs map[string]string
		Events  [][]int
	}
	observe(t, root, "ArtifactFixture::System", compileModel+`events=[]
def record(event,args):
    if event=="open": events.append([0,args[2]])
    elif event in {"os.mkdir","os.rename","os.remove","os.rmdir"}: events.append([1])
sys.addaudithook(record)
outputs,_=generate(graph,compiled,behaviors,"independent-fixture")
print(json.dumps(dict(events=events.copy(),outputs={"/".join(p):v for p,v in outputs.items()})))`, &got)
	for _, event := range got.Events {
		if len(event) != 2 || event[1]&(os.O_WRONLY|os.O_RDWR|os.O_CREATE) != 0 {
			t.Fatal("filesystem mutation", event)
		}
	}
	if len(got.Outputs) != 1 || got.Outputs["src/System/selected/contracts/types.gen.go"] != read(t, "testdata/types.golden") {
		t.Fatal(got.Outputs)
	}
}

func TestMovedComponentExecutable(t *testing.T) {
	root := fixture(t, "relocated")
	var outputs map[string]string
	observe(t, root, assembly, compileModel+`outputs,_=generate(graph,compiled,behaviors,"fixture")
print(json.dumps({"/".join(p):v for p,v in outputs.items()}))`, &outputs)
	if _, ok := outputs["src/Assembly/east/workflow/workflow_compute.gen.go"]; ok || outputs["src/Assembly/relocated/workflow/workflow_compute.gen.go"] == "" {
		t.Fatal("incorrect workflow location")
	}
	if _, err := os.Stat(filepath.Join(root, "planning/task-ledger")); !os.IsNotExist(err) {
		t.Fatal("unexpected task ledger", err)
	}
	write(t, root, "go.mod", read(t, "../../../go.mod"))
	for _, path := range []string{"src/Syseng/modelruntime", "src/Syseng/modelvalue"} {
		if err := os.CopyFS(filepath.Join(root, path), os.DirFS(filepath.Join("../../..", path))); err != nil {
			t.Fatal(err)
		}
	}
	for path, src := range outputs {
		write(t, root, path, src)
	}
	write(t, root, "fixture_test.go", read(t, "testdata/fixture_test.go"))
	ctx, cancel := context.WithTimeout(t.Context(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool("GO", "go"), "test", "-count=1", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH=/bin:/usr/bin", "GOTOOLCHAIN=local", "GOWORK=off")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
}
