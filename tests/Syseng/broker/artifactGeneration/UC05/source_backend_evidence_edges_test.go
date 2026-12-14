package verification_test

import (
	"slices"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05PortableOwnerPreservesQuotesInStringFacts(t *testing.T) {
	unit := uc05ScriptBooleanUnit("logic", "quoted")
	text := "\"hello\""
	decl := &unit.Declarations[0]
	decl.Inputs = nil
	decl.Outputs[0].TypeIdentity = "ScalarValues::String"
	decl.RequiredDefinitions = []string{"ScalarValues::String"}
	decl.Body = &brokercontracts.SourceExpression{
		Form: brokercontracts.SourceExpressionFormLiteral, Value: &text, TypeIdentity: "ScalarValues::String",
	}
	for _, backend := range []struct{ language, runtime string }{
		{"Rust", "feature_gate/logic/quoted.rs"},
		{"TypeScript", "feature_gate/logic/quoted.ts"},
		{"JavaScript", "feature_gate/logic/quoted.mjs"},
	} {
		t.Run(backend.language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "quoted-"+backend.language, backend.language, []brokercontracts.SourceGenerationUnit{unit}, nil)
			for _, artifact := range reply.Files {
				if artifact.Path == backend.runtime {
					if !strings.Contains(artifact.Contents, "\\\"hello\\\"") && !strings.Contains(artifact.Contents, "'\"hello\"'") {
						t.Fatalf("decoded String contents were changed: %s", artifact.Contents)
					}
					return
				}
			}
			t.Fatalf("missing runtime file in %#v", reply)
		})
	}
}

func TestUC05ScriptOwnerStubDoesNotUseShadowedError(t *testing.T) {
	unit := uc05ScriptBooleanUnit("logic", "broken")
	unit.Declarations[0].Inputs[0].Name = "Error"
	for _, backend := range []struct{ language, runtime string }{
		{"TypeScript", "feature_gate/logic/broken.ts"},
		{"JavaScript", "feature_gate/logic/broken.mjs"},
	} {
		t.Run(backend.language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "error-shadow-"+backend.language, backend.language, []brokercontracts.SourceGenerationUnit{unit}, nil)
			if !slices.Contains(reply.RemainingImplementation, backend.runtime) {
				t.Fatalf("missing typed fallback in %#v", reply)
			}
			for _, file := range reply.Files {
				if file.Path == backend.runtime && (strings.Contains(file.Contents, "new Error") ||
					!strings.Contains(file.Contents, "unimplemented")) {
					t.Fatalf("stub relies on shadowed binding: %s", file.Contents)
				}
			}
		})
	}
}

func TestUC05PortableOwnerReportsEveryBlockedDefinition(t *testing.T) {
	units := uc05ScriptFeatureGate()
	consumer, first := &units[0], &units[2]
	consumer.QualifiedName = "feature_gate::app::choose"
	consumer.Declarations[0].QualifiedName = consumer.QualifiedName
	consumer.Declarations[0].Body.Operands = []brokercontracts.SourceExpression{
		uc05Reference(consumer.QualifiedName + "::left"), uc05Reference(consumer.QualifiedName + "::right"),
	}
	second := uc05ScriptBooleanUnit("another", "class")
	second.Declarations[0].Body = first.Declarations[0].Body
	second.UnresolvedDependencies = []string{"feature_gate::unknown::two"}
	first.UnresolvedDependencies = []string{"feature_gate::unknown::one"}
	consumer.Declarations[0].RequiredDefinitions = append(consumer.Declarations[0].RequiredDefinitions, second.QualifiedName)
	units = append(units, second)
	for _, language := range []string{"Rust", "TypeScript", "JavaScript"} {
		t.Run(language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "required-"+language, language, units, nil)
			for _, target := range []string{first.QualifiedName, second.QualifiedName} {
				if !slices.Contains(reply.UnresolvedDependencies, "required declaration is blocked: "+target) {
					t.Fatalf("dependency diagnostics omit %s: %#v", target, reply)
				}
			}
		})
	}
}

func TestUC05ScriptOwnerReportsCallersOfShadowedLocalStub(t *testing.T) {
	fixture := uc05ScriptFeatureGate()
	unit := uc05ScriptBooleanUnit("logic", "pair")
	callee := fixture[2].Declarations[0]
	callee.QualifiedName = unit.QualifiedName + "::ready"
	callee.Body.Operands = []brokercontracts.SourceExpression{
		uc05Reference(callee.QualifiedName + "::left"), uc05Reference(callee.QualifiedName + "::right"),
	}
	shadowed := uc05ScriptFeatureGate()[0].Declarations[0]
	shadowed.QualifiedName = unit.QualifiedName + "::shadowed"
	shadowed.Inputs[0].Name = "ready"
	shadowed.RequiredDefinitions = []string{callee.QualifiedName}
	shadowed.Body.Value = &callee.QualifiedName
	shadowed.Body.Operands = []brokercontracts.SourceExpression{
		uc05Reference(shadowed.QualifiedName + "::ready"), uc05Reference(shadowed.QualifiedName + "::right"),
	}
	unit.Declarations = []brokercontracts.SourceDeclaration{callee, shadowed}
	external := fixture[0]
	external.Declarations[0].RequiredDefinitions = []string{shadowed.QualifiedName}
	external.Declarations[0].Body.Value = &shadowed.QualifiedName

	for _, backend := range []struct{ language, caller, called string }{
		{"TypeScript", "feature_gate/app/use.ts", "feature_gate/logic/pair.ts"},
		{"JavaScript", "feature_gate/app/use.mjs", "feature_gate/logic/pair.mjs"},
	} {
		t.Run(backend.language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "local-shadow-"+backend.language, backend.language,
				[]brokercontracts.SourceGenerationUnit{external, unit}, nil)
			if !slices.Contains(reply.RemainingImplementation, backend.caller) ||
				!slices.Contains(reply.RemainingImplementation, backend.called) {
				t.Fatalf("caller of newly stubbed declaration advertised as complete: %#v", reply)
			}
		})
	}
}

func TestUC05ScriptOwnerRejectsTypeScriptThisPseudoParameter(t *testing.T) {
	unit := uc05ScriptBooleanUnit("logic", "identity")
	unit.Declarations[0].Inputs = []brokercontracts.SourceParameter{uc05BooleanParameter("this")}
	value := uc05Reference(unit.QualifiedName + "::this")
	unit.Declarations[0].Body = &value
	independent := uc05ScriptFeatureGate()[2]
	for _, language := range []string{"TypeScript", "JavaScript"} {
		t.Run(language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "pseudo-param-"+language, language, []brokercontracts.SourceGenerationUnit{unit, independent}, nil)
			if !reply.Incomplete || !slices.Contains(reply.AffectedParts, unit.QualifiedName) || len(reply.Files) == 0 {
				t.Fatalf("invalid positional parameter did not isolate the affected unit: %#v", reply)
			}
			for _, file := range reply.Files {
				if !strings.HasPrefix(file.Path, "feature_gate/logic/ready.") {
					t.Fatalf("model parameter was emitted as a TypeScript pseudo-parameter: %s", file.Path)
				}
			}
		})
	}
}

func TestUC05PortableOwnerDoesNotInferAGroupedParameterIdentity(t *testing.T) {
	unit := uc05ScriptBooleanUnit("logic", "group")
	decl := &unit.Declarations[0]
	decl.QualifiedName += "::choose"
	ref := uc05Reference(unit.QualifiedName + "::left")
	decl.Body = &ref
	for _, language := range []string{"Rust", "TypeScript", "JavaScript"} {
		t.Run(language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "ambiguous-parameter-"+language, language, []brokercontracts.SourceGenerationUnit{unit}, nil)
			if len(reply.Files) == 0 || len(reply.Files) != len(reply.RemainingImplementation) {
				t.Fatalf("unproven parameter binding was not a typed fallback: %#v", reply)
			}
		})
	}
}
