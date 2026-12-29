package gocompiler

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func ref(id string) any { return map[string]any{"@id": id} }

func item(id, name string, members ...string) Element {
	owned := make([]any, len(members))
	for i, member := range members {
		owned[i] = ref(member)
	}
	return Element{
		"@id": id, "@type": "ItemDefinition", "qualifiedName": "Fixture::" + name,
		"ownedMember": owned, "sysx:sourceLine": 1,
	}
}

func field(id, name, definition string) Element {
	return Element{
		"@id": id, "@type": "ItemUsage", "declaredName": name,
		"definition": ref(definition), "sysx:sourceLine": 1,
	}
}

type Element map[string]any
type catalogResult struct {
	Module  string
	Paths   map[string]string
	Owners  map[string][]string
	Users   map[string][][]string
	Symbols map[string]string
	Factory string
}

// Observe the planning library directly. Go owns the fixtures and assertions.
func render(t *testing.T, input any, setup string) catalogResult {
	t.Helper()
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "python3", "-B", "-c", `import sys,json
from pathlib import Path
from types import SimpleNamespace
from go_compiler_contracts import Catalog, MODULE, Package
from go_compiler_model import Model, discover, export_model
from go_compiler_emit import contract_factory
r=json.load(sys.stdin)
factory=""
`+setup+`
print(json.dumps(dict(Module=MODULE, Paths={"/".join(k):v for k,v in catalog.render("fixture")},
    Owners=catalog.owners, Users={k:list(v) for k,v in catalog.users.items()},
    Symbols=catalog.symbols, Factory=factory)))`)
	cmd.Dir = "../../../planning"
	cmd.Stdin = bytes.NewReader(data)
	var diag bytes.Buffer
	cmd.Stderr = &diag
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("render: %v %s", err, diag.String())
	}
	var result catalogResult
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestSharedRootContractClosureBreaksComponentImportCycle(t *testing.T) {
	elements := []Element{
		item("reply", "Reply", "reply-call"),
		field("reply-call", "Call", "workflow-call"),
		item("workflow-call", "WorkflowCall", "call-draft"),
		field("call-draft", "Draft", "draft"),
		item("draft", "Draft", "draft-role", "draft-part"),
		field("draft-role", "Role", "caller-role"),
		field("draft-part", "Part", "model-part"),
		{"@id": "caller-role", "@type": "EnumerationDefinition", "qualifiedName": "Fixture::CallerRole", "member": []any{ref("engineer")}},
		{"@id": "engineer", "@type": "EnumerationUsage", "declaredName": "engineer"},
		{"@id": "engineer-call", "@type": "ItemDefinition", "qualifiedName": "Fixture::EngineerCall", "isAbstract": true, "sysx:sourceLine": 1},
		{"@id": "workflow-call-subclass", "@type": "Subclassification", "general": ref("engineer-call")},
		item("model-part", "ModelPart"),
	}
	for i := range elements {
		if elements[i]["@id"] == "workflow-call" {
			elements[i]["ownedSubclassification"] = []any{ref("workflow-call-subclass")}
		}
	}

	owners := map[string][]string{
		"reply": {"System"}, "workflow-call": {"System", "broker"}, "draft": {"System"},
		"caller-role": {"System"}, "model-part": {"System"}, "engineer-call": {"System"},
	}
	symbols := map[string]string{
		"reply": "Reply", "workflow-call": "WorkflowCall", "draft": "Draft",
		"caller-role": "CallerRole", "model-part": "ModelPart", "engineer-call": "EngineerCall",
	}

	catalog := render(t, map[string]any{"elements": elements, "owners": owners, "symbols": symbols, "paths": [][]string{{"System"}, {"System", "broker"}}}, `
catalog=Catalog(Model(r["elements"]),[SimpleNamespace(path=tuple(p), ports=()) for p in r["paths"]],{},())
catalog.owners={k:tuple(v) for k,v in r["owners"].items()}
catalog.symbols=r["symbols"]`)
	paths := catalog.Paths
	dependencies := make(map[string]map[string]bool, len(paths))
	importLine := regexp.MustCompile("^\\s*\\w+ \"([^\"]+)\"$")
	for path, source := range paths {
		packagePath := strings.TrimSuffix(path, "/types.gen.go")
		importPath := catalog.Module + "/" + packagePath
		dependencies[importPath] = map[string]bool{}
		for _, line := range strings.Split(source, "\n") {
			match := importLine.FindStringSubmatch(line)
			if len(match) == 2 {
				generated := strings.TrimPrefix(match[1], catalog.Module+"/") + "/types.gen.go"
				if _, ok := paths[generated]; ok {
					dependencies[importPath][match[1]] = true
				}
			}
		}
	}

	pending := make(map[string]map[string]bool, len(dependencies))
	for name, imports := range dependencies {
		pending[name] = imports
	}
	for len(pending) > 0 {
		ready := make([]string, 0)
		for name, imports := range pending {
			blocked := false
			for imported := range imports {
				if _, stillPending := pending[imported]; stillPending {
					blocked = true
					break
				}
			}
			if !blocked {
				ready = append(ready, name)
			}
		}
		if len(ready) == 0 {
			t.Fatalf("generated contract package cycle: %v", pending)
		}
		for _, name := range ready {
			delete(pending, name)
		}
	}

	root := paths["src/System/contracts/types.gen.go"]
	broker := paths["src/System/broker/contracts/types.gen.go"]
	base := paths["src/System/internal/contractbase/types.gen.go"]
	for _, name := range []string{"Draft", "CallerRole", "ModelPart"} {
		if !strings.Contains(root, "type "+name+" = contractbase."+name) || !strings.Contains(base, "type "+name+" ") {
			t.Errorf("shared root contract %s was not re-exported from contractbase", name)
		}
	}
	for _, check := range []struct{ source, fragment string }{
		{root, "const CallerRoleEngineer CallerRole = contractbase.CallerRoleEngineer"},
		{root, "type EngineerCall interface"},
		{broker, "func (WorkflowCall) IsEngineerCall() {}"},
		{broker, "contractbase \"github.com/rabii-chaarani/syseng/src/System/internal/contractbase\""},
	} {
		if !strings.Contains(check.source, check.fragment) {
			t.Errorf("generated source missing %q", check.fragment)
		}
	}
	if strings.Contains(root, "type EngineerCall = contractbase.EngineerCall") {
		t.Fatal("abstract root type was incorrectly moved into contractbase")
	}
	if strings.Contains(broker, "\"github.com/rabii-chaarani/syseng/src/System/contracts\"") {
		t.Fatal("broker contracts imported root contracts")
	}
}

func TestVariantBelowConcreteRequestKeepsInheritedFields(t *testing.T) {
	source := strings.Join([]string{
		"",
		"        package Fixture {",
		"            private import ScalarValues::*;",
		"            abstract item def Request;",
		"            item def Submit :> Request { attribute nameText : String; }",
		"            item def BatchSubmit :> Submit { attribute entries : String[*]; }",
		"            item def Unrelated;",
		"            port def Wire { in item request : Request; }",
		"            part def Assembly { port server : Wire; }",
		"        }",
		"        ",
	}, "\n")
	root := t.TempDir()
	fixture := filepath.Join(root, "fixture.sysml")
	if err := os.WriteFile(fixture, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	sysml := os.Getenv("SYSML")
	if sysml == "" {
		sysml = "sysml"
	}
	catalog := render(t, []string{sysml, root, fixture, "Fixture::Assembly"}, `
model=export_model(r[0],Path(r[1]),[Path(r[2])])
catalog=Catalog(model,discover(model,r[3]),{},[])`)
	var contracts strings.Builder
	for _, source := range catalog.Paths {
		contracts.WriteString(source + "\n")
	}
	generated := contracts.String()
	for _, fragment := range []string{
		"func (BatchSubmit) IsRequest() {}",
		"return \"Fixture::BatchSubmit\"",
	} {
		if !strings.Contains(generated, fragment) {
			t.Errorf("generated contracts missing %q", fragment)
		}
	}
	const batchStruct = "type BatchSubmit struct {"
	start := strings.Index(generated, batchStruct)
	if start < 0 {
		t.Fatal("generated contracts missing BatchSubmit struct")
	}
	fieldsStart := start + len(batchStruct)
	end := strings.Index(generated[fieldsStart:], "}")
	if end < 0 {
		t.Fatal("generated BatchSubmit struct is unterminated")
	}
	fields := generated[fieldsStart : fieldsStart+end]
	for _, fragment := range []string{"NameText string", "Entries modelvalue.List[string]"} {
		if !strings.Contains(fields, fragment) {
			t.Errorf("BatchSubmit fields missing %q", fragment)
		}
	}
	if strings.Contains(generated, "Unrelated") {
		t.Fatal("unrelated model type was generated")
	}
}

func TestConcreteRequestAndReplySubtypesAreGenerated(t *testing.T) {
	elements := []Element{
		{"@id": "port", "@type": "PortUsage", "definition": ref("wire")},
		{"@id": "wire", "@type": "PortDefinition", "qualifiedName": "Fixture::Wire", "ownedMember": []any{ref("request-field"), ref("reply-field")}},
		{"@id": "request-field", "@type": "ItemUsage", "declaredName": "request", "direction": "in", "definition": ref("request"), "sysx:sourceLine": 1},
		{"@id": "reply-field", "@type": "ItemUsage", "declaredName": "reply", "direction": "out", "definition": ref("reply"), "sysx:sourceLine": 1},
		{"@id": "request", "@type": "ItemDefinition", "qualifiedName": "Fixture::Request", "isAbstract": true, "sysx:sourceLine": 1},
		{"@id": "reply", "@type": "ItemDefinition", "qualifiedName": "Fixture::Reply", "isAbstract": true, "sysx:sourceLine": 1},
		{"@id": "request-subtype", "@type": "ItemDefinition", "qualifiedName": "Fixture::SubmitRequest", "sysx:sourceLine": 1, "ownedSubclassification": []any{ref("request-generalization")}},
		{"@id": "request-generalization", "@type": "Subclassification", "general": ref("request")},
		{"@id": "reply-subtype", "@type": "ItemDefinition", "qualifiedName": "Fixture::SubmittedReply", "sysx:sourceLine": 1, "ownedSubclassification": []any{ref("reply-generalization")}},
		{"@id": "reply-generalization", "@type": "Subclassification", "general": ref("reply")},
		{"@id": "port-request", "@type": "ItemDefinition", "qualifiedName": "Fixture::PortRequest", "sysx:sourceLine": 1, "ownedSubclassification": []any{ref("port-request-generalization")}},
		{"@id": "port-request-generalization", "@type": "Subclassification", "general": ref("request")},
		{"@id": "port-reply", "@type": "ItemDefinition", "qualifiedName": "Fixture::PortReply", "sysx:sourceLine": 1, "ownedSubclassification": []any{ref("port-reply-generalization")}},
		{"@id": "port-reply-generalization", "@type": "Subclassification", "general": ref("reply")},
	}
	cli := []string{"System", "cli"}
	catalog := render(t, map[string]any{"elements": elements, "cli": cli, "ports": []string{"port"}, "broker": []string{"System", "broker"}, "types": []string{"Fixture::SubmitRequest", "Fixture::SubmittedReply"}}, `
model=Model(r["elements"])
cli=SimpleNamespace(path=tuple(r["cli"]),ports=tuple(r["ports"]))
broker=SimpleNamespace(path=tuple(r["broker"]),ports=())
catalog=Catalog(model,(cli,broker),{broker.path:{"types":r["types"]}},[])
factory=contract_factory(model,catalog,Package(cli.path+("contracts",),"contracts","fixture"),cli)`)
	for _, id := range []string{"port-request", "request-subtype"} {
		if !slices.ContainsFunc(catalog.Users[id], func(path []string) bool { return slices.Equal(path, cli) }) {
			t.Errorf("missing CLI user for %s", id)
		}
	}
	for id, want := range map[string]string{
		"port-request": "PortRequest",
		"port-reply":   "PortReply",
	} {
		if got := catalog.Symbols[id]; got != want {
			t.Errorf("%s symbol = %q, want %q", id, got, want)
		}
	}
	for id, want := range map[string][]string{
		"request-subtype": {"System", "broker"},
		"reply-subtype":   {"System", "broker"},
	} {
		if got := catalog.Owners[id]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s owner = %v, want %v", id, got, want)
		}
	}

	factory := catalog.Factory
	for _, name := range []string{"Fixture::PortRequest", "Fixture::PortReply", "Fixture::SubmitRequest"} {
		if !strings.Contains(factory, "case \""+name+"\":") {
			t.Errorf("contract factory missing case for %s", name)
		}
	}
	outputs := catalog.Paths
	shared := outputs["src/System/contracts/types.gen.go"]
	broker := outputs["src/System/broker/contracts/types.gen.go"]
	for _, check := range []struct{ source, fragment string }{
		{shared, "type PortRequest struct"},
		{shared, "func (PortRequest) IsRequest() {}"},
		{shared, "type PortReply struct"},
		{shared, "func (PortReply) IsReply() {}"},
		{broker, "type SubmitRequest struct"},
		{broker, "func (SubmitRequest) IsRequest() {}"},
		{broker, "type SubmittedReply struct"},
		{broker, "func (SubmittedReply) IsReply() {}"},
	} {
		if !strings.Contains(check.source, check.fragment) {
			t.Errorf("generated source missing %q", check.fragment)
		}
	}
}
