package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSingleReferenceIDRequiresOneRawReferenceArray(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
		ok    bool
	}{
		{"one", []any{map[string]any{"@id": "element"}}, "element", true},
		{"object", map[string]any{"@id": "element"}, "", false},
		{"empty", []any{}, "", false},
		{"multiple", []any{map[string]any{"@id": "a"}, map[string]any{"@id": "b"}}, "", false},
		{"missing id", []any{map[string]any{}}, "", false},
		{"empty id", []any{map[string]any{"@id": ""}}, "", false},
		{"wrong id type", []any{map[string]any{"@id": 1}}, "", false},
		{"malformed entry", []any{"element"}, "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := singleReferenceID(test.value)
			if (err == nil) != test.ok || got != test.want {
				t.Fatalf("singleReferenceID(%v) = %q, %v; want %q, success=%v",
					test.value, got, err, test.want, test.ok)
			}
		})
	}
}

func TestModeledBindingsRejectsMalformedClientAndSupplierReferences(t *testing.T) {
	root := t.TempDir()
	env := environment{root: root, verification: filepath.Join(root, "model", "verification")}
	caseRef := map[string]any{"@id": "case"}
	procedureRef := map[string]any{"@id": "procedure"}
	valid := map[string]any{
		"@id": "link", "@type": "Dependency", "declaredName": "modeledVerification-case",
		"client": []any{caseRef}, "supplier": []any{procedureRef},
	}
	graph := []map[string]any{
		{"@id": "case", "@type": "VerificationCaseDefinition", "declaredShortName": "VC-UC01-01"},
		{"@id": "procedure", "@type": "AnalysisCaseDefinition", "declaredName": "check",
			"sysx:sourceDocument": "model/verification/UC01/UC01_execution.sysml"},
		valid,
	}
	required := map[string]bool{"VC-UC01-01": true}
	if _, _, err := modeledBindings(env, graph, required, []map[string]any{valid}); err != nil {
		t.Fatalf("valid binding rejected: %v", err)
	}

	tests := []struct {
		name  string
		field string
		value any
	}{
		{"client object", "client", caseRef},
		{"client missing id", "client", []any{map[string]any{}}},
		{"client empty id", "client", []any{map[string]any{"@id": ""}}},
		{"supplier object", "supplier", procedureRef},
		{"supplier missing id", "supplier", []any{map[string]any{}}},
		{"supplier empty id", "supplier", []any{map[string]any{"@id": ""}}},
		{"supplier multiple", "supplier", []any{procedureRef, procedureRef}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			link := cloneLink(valid)
			link[test.field] = test.value
			if _, _, err := modeledBindings(env, graph, required, []map[string]any{link}); err == nil {
				t.Fatal("accepted malformed client or supplier reference")
			}
		})
	}
}

func TestOwnerTraversalRequiresObjectsForNonemptyOwners(t *testing.T) {
	owner := []any{map[string]any{"@id": "owner"}}
	if _, _, err := ownerID(owner); err == nil {
		t.Fatal("accepted a non-object owner reference")
	}
	if _, err := resolvedName(map[string]any{
		"@id": "procedure", "declaredName": "check", "owner": owner,
	}, map[string]map[string]any{"owner": {"@id": "owner"}}); err == nil {
		t.Fatal("resolved a procedure through a non-object owner reference")
	}

	env, enrollment, _ := validRegistry(t)
	graph := []map[string]any{
		{"@id": "case", "@type": "VerificationCaseDefinition", "declaredShortName": "VC-UC01-01"},
		{"@id": "procedure", "@type": "AnalysisCaseDefinition", "declaredName": "check",
			"owner": owner, "sysx:sourceDocument": "model/verification/UC01/UC01_execution.sysml"},
		{"@id": "link", "@type": "Dependency", "declaredName": "modeledVerification-case",
			"client":   []any{map[string]any{"@id": "case"}},
			"supplier": []any{map[string]any{"@id": "procedure"}}},
	}
	_ = enrollment
	if _, _, err := modeledBindings(env, graph, map[string]bool{"VC-UC01-01": true}, nil); err == nil {
		t.Fatal("accepted a non-object supplier owner")
	}
}

func TestTraceWrongInvocationRequiresIdentitySentinel(t *testing.T) {
	if err := requireIdentityError(errTraceEvidenceIdentity); err != nil {
		t.Fatalf("identity sentinel rejected: %v", err)
	}
	if err := requireIdentityError(errors.New("unrelated read failure")); err == nil {
		t.Fatal("unrelated error satisfied wrong-invocation control")
	}
	if err := requireIdentityError(nil); err == nil {
		t.Fatal("accepted evidence with the same invocation identity")
	}
}

func TestInvalidCLIArgumentsUseUsageExitStatus(t *testing.T) {
	if got := commandExitCode(errInvalidCLIArguments); got != 2 {
		t.Fatalf("commandExitCode() = %d, want 2", got)
	}
	if got := commandExitCode(errors.New("runner failure")); got != 1 {
		t.Fatalf("commandExitCode() = %d, want 1 for runner errors", got)
	}
}

func TestEvidenceValuesRequireNamedPinsAndPresentValues(t *testing.T) {
	tests := []struct {
		name   string
		report string
		ok     bool
	}{
		{"valid null", "{\"checks\":[{\"values\":[{\"name\":\"optional\",\"value\":null}]}]}", true},
		{"missing name", "{\"checks\":[{\"values\":[{\"value\":\"x\"}]}]}", false},
		{"wrong name type", "{\"checks\":[{\"values\":[{\"name\":1,\"value\":\"x\"}]}]}", false},
		{"missing value", "{\"checks\":[{\"values\":[{\"name\":\"x\"}]}]}", false},
		{"wrong values type", "{\"checks\":[{\"values\":null}]}", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			values, err := (evidence{caseID: "VC-UC01-01", report: test.report}).values()
			if (err == nil) != test.ok {
				t.Fatalf("values() error = %v, want success=%v", err, test.ok)
			}
			if test.ok && !values.Has("optional") {
				t.Fatal("null observation value was lost")
			}
		})
	}
}

func TestTraceControlsRequireStringLineArrays(t *testing.T) {
	tests := []string{
		"{\"checks\":[{\"values\":[]}]}",
		"{\"checks\":[{\"values\":[],\"lines\":\"not an array\"}]}",
		"{\"checks\":[{\"values\":[],\"lines\":[1]}]}",
	}
	for _, report := range tests {
		item := evidence{caseID: "VC-UC01-01", report: report}
		if _, _, err := boundedTrace(item, []string{"event"}); err == nil {
			t.Fatalf("accepted invalid trace lines in %s", report)
		}
		if _, err := changedTrace(item, func(lines []string) []string { return lines }); err == nil {
			t.Fatalf("mutated invalid trace lines in %s", report)
		}
	}
}

func TestRegistryRejectsMalformedScenarioTraceAndProviderShapes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*orderedObject)
	}{
		{"trace null", func(scope *orderedObject) {
			scope.Set("trace", nil)
		}},
		{"trace missing evaluator", func(scope *orderedObject) {
			scope.Set("trace", newObject())
		}},
		{"provider null", func(scope *orderedObject) {
			scope.Set("provider", nil)
		}},
		{"scenario name missing", func(scope *orderedObject) {
			scenario := newObject()
			scenario.Set("args", "Fixture::Example")
			scope.Set("scenarios", []any{scenario})
		}},
		{"scenario args wrong type", func(scope *orderedObject) {
			scenario := newObject()
			scenario.Set("name", "example")
			scenario.Set("args", 1)
			scope.Set("scenarios", []any{scenario})
		}},
		{"explicit verdict invalid", func(scope *orderedObject) {
			scenario := newObject()
			scenario.Set("name", "example")
			scenario.Set("args", "Fixture::Example")
			scenario.Set("verdict", "maybe")
			scope.Set("scenarios", []any{scenario})
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			env, enrollment, scope := validRegistry(t)
			test.mutate(scope)
			if _, err := validateRegistry(env, enrollment); err == nil {
				t.Fatal("accepted malformed registry shape")
			}
		})
	}
}

func TestRegistryRejectsNonStringProviderBindingBody(t *testing.T) {
	env, enrollment, scope := validRegistry(t)
	workflow := filepath.Join(env.root, "workflow.sysml")
	if err := os.WriteFile(workflow, []byte("package Fixture;"), 0o600); err != nil {
		t.Fatal(err)
	}
	bindings := filepath.Join(env.tests, "bindings.json")
	if err := os.WriteFile(bindings, []byte("{\"checkAction\":1}"), 0o600); err != nil {
		t.Fatal(err)
	}
	provider := newObject()
	provider.Set("workflow", "workflow.sysml")
	provider.Set("bindings", "bindings.json")
	scope.Set("provider", provider)
	if _, err := validateRegistry(env, enrollment); err == nil {
		t.Fatal("accepted a non-string provider binding body")
	}
}

func TestRegistryAllowsEmptyScenarioArgs(t *testing.T) {
	env, enrollment, scope := validRegistry(t)
	scenario := newObject()
	scenario.Set("name", "zeroArgumentCall")
	scenario.Set("args", "")
	scope.Set("scenarios", []any{scenario})
	if count, err := validateRegistry(env, enrollment); err != nil || count != 1 {
		t.Fatalf("empty args validation = (%d, %v), want (1, nil)", count, err)
	}
}

func validRegistry(t *testing.T) (environment, *orderedObject, *orderedObject) {
	t.Helper()
	root := t.TempDir()
	fixture := filepath.Join(root, "fixture.sysml")
	if err := os.WriteFile(fixture, []byte("package Fixture;"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := environment{
		root: root, tests: root, model: filepath.Join(root, "model"),
		verification: filepath.Join(root, "model", "verification"),
		scenarios:    filepath.Join(root, "Stage9_scenarios.json"),
	}
	scenario := newObject()
	scenario.Set("name", "example")
	scenario.Set("args", "Fixture::Example")
	scope := newObject()
	scope.Set("fixture", "fixture.sysml")
	scope.Set("subject", "Fixture::System")
	scope.Set("scenarios", []any{scenario})
	enrollment := newObject()
	enrollment.Set("VC-UC01-01", scope)
	return env, enrollment, scope
}
