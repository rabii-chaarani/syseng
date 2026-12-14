package modeladapter_test

import (
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestInspectSourceGenerationProjectsLiteralResultTypes(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-literal-types", SnapshotId: "snapshot-literal-types"}
	const entry = "model/entry.sysml"
	root := writeEvidenceFixture(t, map[string]string{entry: `package Example {
    private import ScalarValues::*;
    calc def Truth { return attribute y : Boolean = true; }
    calc def Count { return attribute y : Integer = 5; }
    calc def Proportion { return attribute y : Real = 2.5; }
    calc def Label { return attribute y : String = "observed"; }
    calc def Forward { in attribute x : Boolean; out attribute y : Boolean = x; }
}`})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: entry, Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
		Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-literal-types", RequestId: "inspect"},
	})
	if result.Blocker != nil || result.SourceGeneration == nil {
		t.Fatalf("source generation did not return native type facts: %+v", result)
	}
	for _, test := range []struct{ name, scalar, value string }{
		{"Truth", "Boolean", "true"}, {"Count", "Integer", "5"}, {"Proportion", "Real", "2.5"}, {"Label", "String", "observed"},
	} {
		declaration := uc05SourceGenerationDeclaration(t, *result.SourceGeneration, "Example::"+test.name)
		body := declaration.Body
		if body == nil || body.Form != contracts.SourceExpressionFormLiteral || body.Value == nil ||
			*body.Value != test.value || body.TypeIdentity != "ScalarValues::"+test.scalar {
			t.Errorf("%s has wrong literal result: %+v", test.name, body)
		}
	}
	declaration := uc05SourceGenerationDeclaration(t, *result.SourceGeneration, "Example::Forward")
	if len(declaration.Outputs) != 1 || declaration.Outputs[0].Name != "y" || declaration.Body == nil ||
		slices.Contains(declaration.RequiredDefinitions, "Example::Forward") {
		t.Fatalf("named output or local reference lost fidelity: %+v", declaration)
	}
	for _, unit := range result.SourceGeneration.Units {
		if len(unit.Gaps) > 0 {
			t.Errorf("valid unit %s contains spurious gaps: %v", unit.QualifiedName, unit.Gaps)
		}
	}
}

func TestInspectSourceGenerationTracesExplicitModelDependencies(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-declared-deps", SnapshotId: "snapshot-declared-deps"}
	const entry = "model/entry.sysml"
	root := writeEvidenceFixture(t, map[string]string{
		entry: `package Example {
    private import DependencyBase::*;
    part def Thing;
    part def Derived :> Base;
    part placed : Base;
    dependency Needs from Thing to Base;
}`,
		"model/base.sysml": `package DependencyBase {
    part def Base;
    part def Unused;
}`,
	})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: entry, Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
		Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-declared-deps", RequestId: "inspect"},
	})
	if result.Blocker != nil || result.SourceGeneration == nil {
		t.Fatalf("source generation did not return native dependencies: %+v", result)
	}
	receipt := *result.SourceGeneration
	names := make([]string, 0, len(receipt.Units))
	for _, unit := range receipt.Units {
		names = append(names, unit.QualifiedName)
	}
	if want := []string{"DependencyBase::Base", "Example::Derived", "Example::Thing", "Example::placed"}; !slices.Equal(names, want) {
		t.Fatalf("exact dependency closure = %v, want %v", names, want)
	}
	for _, name := range []string{"Example::Thing", "Example::Derived"} {
		declaration := uc05SourceGenerationDeclaration(t, receipt, name)
		if !slices.Contains(declaration.RequiredDefinitions, "DependencyBase::Base") {
			t.Errorf("%s dropped its declared dependency: %v", name, declaration.RequiredDefinitions)
		}
	}
	for _, unit := range receipt.Units {
		if unit.QualifiedName == "Example::placed" && (len(unit.Declarations) > 0 || len(unit.Gaps) == 0) {
			t.Errorf("unsupported named part failed to report an attributable declaration gap: %+v", unit)
		}
	}
}

func TestInspectSourceGenerationFollowsDeclaredResultMembership(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-result-member", SnapshotId: "snapshot-result-member"}
	const entry = "model/entry.sysml"
	root := writeEvidenceFixture(t, map[string]string{entry: `package Example {
    private import ScalarValues::Boolean;
    calc def Forward {
        in attribute x : Boolean;
        in attribute y : Boolean;
        return attribute z : Boolean;
        x and not y
    }
    calc def Many {
        in attribute x : Boolean;
        out attribute y : Boolean;
        return attribute z : Boolean = x;
    }
}`})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: entry, Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
		Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-result-member", RequestId: "inspect"},
	})
	if result.Blocker != nil || result.SourceGeneration == nil {
		t.Fatalf("source generation did not return result facts: %+v", result)
	}
	receipt := *result.SourceGeneration
	forward := uc05SourceGenerationDeclaration(t, receipt, "Example::Forward")
	if forward.Body == nil || forward.Body.Value == nil || *forward.Body.Value != "and" ||
		len(forward.Body.Operands) != 2 || forward.Body.Operands[1].Value == nil || *forward.Body.Operands[1].Value != "not" ||
		slices.Contains(forward.RequiredDefinitions, "ControlFunctions::and") || slices.Contains(forward.RequiredDefinitions, "DataFunctions::not") {
		t.Errorf("declared result expression did not project independent of emission prerequisites: %+v", forward)
	}
	many := uc05SourceGenerationDeclaration(t, receipt, "Example::Many")
	if len(many.Outputs) != 2 || many.Body != nil {
		t.Fatalf("multiple outputs got an invented single-expression body: %+v", many)
	}
}

func TestInspectSourceGenerationBindsNamedOperandsToDeclaredInputs(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-named-argument", SnapshotId: "snapshot-named-argument"}
	const entry = "model/entry.sysml"
	root := writeEvidenceFixture(t, map[string]string{entry: `package Calls {
    private import ScalarValues::Boolean;
    calc def G {
        in attribute x : Boolean;
        in attribute y : Boolean;
        return attribute result : Boolean;
        x
    }
    calc def F {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = G(y = left, x = right);
    }
    calc def Positional {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = G(left, right);
    }
}`})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: entry, Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
		Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-named-argument", RequestId: "inspect"},
	})
	if result.Blocker != nil || result.SourceGeneration == nil {
		t.Fatalf("source generation did not return call operand facts: %+v", result)
	}
	for _, test := range []struct{ name, first, second string }{
		{"F", "right", "left"}, {"Positional", "left", "right"},
	} {
		name := "Calls::" + test.name
		body := uc05SourceGenerationDeclaration(t, *result.SourceGeneration, name).Body
		if body == nil || body.Value == nil || *body.Value != "Calls::G" || len(body.Operands) != 2 {
			t.Fatalf("%s did not project the two-operand call: %+v", name, body)
		}
		for index, want := range []string{test.first, test.second} {
			operand := body.Operands[index]
			if operand.Value == nil || *operand.Value != name+"::"+want {
				t.Errorf("%s operand %d = %+v, want qualified binding for %s", name, index, operand, want)
			}
		}
	}
}
