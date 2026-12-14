package verification_test

import (
	"slices"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05ScriptOwnerOmitsImportsFromBlockedModule(t *testing.T) {
	target := uc05ScriptBooleanUnit("logic", "class")
	target.Declarations[0].Body = uc05ScriptFeatureGate()[2].Declarations[0].Body
	target.Declarations[0].Body.Operands = []brokercontracts.SourceExpression{
		uc05Reference(target.QualifiedName + "::left"),
		uc05Reference(target.QualifiedName + "::right"),
	}
	mixed := uc05ScriptBooleanUnit("app", "pair")
	use := uc05ScriptFeatureGate()[0].Declarations[0]
	use.QualifiedName = mixed.QualifiedName + "::choose"
	use.RequiredDefinitions = []string{target.QualifiedName}
	use.Body.Value = &target.QualifiedName
	use.Body.Operands = []brokercontracts.SourceExpression{
		uc05Reference(use.QualifiedName + "::left"),
		uc05Reference(use.QualifiedName + "::right"),
	}
	truth := "true"
	mixed.Declarations = []brokercontracts.SourceDeclaration{
		use,
		{
			QualifiedName: mixed.QualifiedName + "::healthy",
			Kind:          "CalculationDefinition",
			Outputs:       []brokercontracts.SourceParameter{uc05BooleanParameter("result")},
			Body: &brokercontracts.SourceExpression{
				Form: brokercontracts.SourceExpressionFormLiteral, TypeIdentity: "ScalarValues::Boolean", Value: &truth,
			},
		},
	}

	for _, backend := range []struct {
		language string
		runtime  string
	}{
		{"TypeScript", "feature_gate/app/pair.ts"},
		{"JavaScript", "feature_gate/app/pair.mjs"},
	} {
		t.Run(backend.language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "blocked-import-"+backend.language, backend.language,
				[]brokercontracts.SourceGenerationUnit{mixed, target}, nil)
			if !reply.Incomplete || !slices.Contains(reply.AffectedParts, target.QualifiedName) ||
				!slices.Contains(reply.RemainingImplementation, backend.runtime) {
				t.Fatalf("blocked module did not propagate to its caller: %#v", reply)
			}
			for _, file := range reply.Files {
				if strings.Contains(file.Path, "/class.") || strings.Contains(file.Contents, "../logic/class.") {
					t.Fatalf("blocked module leaked into %#v", file)
				}
				if file.Path == backend.runtime &&
					(!strings.Contains(file.Contents, "unimplemented") || !strings.Contains(file.Contents, "return true;")) {
					t.Fatalf("lost verified stub or independent function: %#v", file)
				}
			}
		})
	}
}

func TestUC05ScriptOwnerProtectsImportedNamesFromParameters(t *testing.T) {
	units := uc05ScriptFeatureGate()
	target := &units[2]
	target.QualifiedName = "feature_gate::logic::left"
	target.Declarations[0].QualifiedName = target.QualifiedName
	target.Declarations[0].Body.Operands = []brokercontracts.SourceExpression{
		uc05Reference(target.QualifiedName + "::left"),
		uc05Reference(target.QualifiedName + "::right"),
	}
	caller := &units[0].Declarations[0]
	caller.RequiredDefinitions = []string{"ScalarValues::Boolean", target.QualifiedName}
	caller.Body.Value = &target.QualifiedName
	for _, backend := range []struct {
		language, path string
	}{
		{"TypeScript", "feature_gate/app/use.ts"},
		{"JavaScript", "feature_gate/app/use.mjs"},
	} {
		t.Run(backend.language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "safe-import-"+backend.language, backend.language, units, nil)
			if reply.Incomplete || len(reply.Blockers) != 0 {
				t.Fatalf("valid qualified target was rejected: %#v", reply)
			}
			for _, file := range reply.Files {
				if file.Path != backend.path {
					continue
				}
				if !strings.Contains(file.Contents, "left as left_feature_gate_logic_left") ||
					!strings.Contains(file.Contents, "return left_feature_gate_logic_left(left, right);") {
					t.Fatalf("caller did not use the protected import name: %s", file.Contents)
				}
				uc05CheckScriptFeatureGate(t, backend.language, reply.Files, "[false,false,false,true]")
				return
			}
			t.Fatalf("missing caller %s in %#v", backend.path, reply.Files)
		})
	}
}
