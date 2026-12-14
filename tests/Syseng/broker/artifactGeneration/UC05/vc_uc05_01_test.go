package verification_test

import (
	"slices"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05RustFeatureGate(t *testing.T) {
	for _, example := range []struct {
		name, operator, expression, truth string
	}{
		{"and", "and", "left && right", "false,false,false,true"},
		{"or", "or", "left || right", "false,true,true,true"},
	} {
		t.Run(example.name, func(t *testing.T) {
			gate := rustFeatureGate(example.operator)
			stub := brokercontracts.SourceGenerationUnit{
				QualifiedName: "feature_gate::logic::adapter", OwningNamespaces: []string{"feature_gate", "feature_gate::logic"},
				Declarations: []brokercontracts.SourceDeclaration{{
					QualifiedName:       "feature_gate::logic::adapter",
					Kind:                "CalculationDefinition",
					RequiredDefinitions: []string{"ScalarValues::Boolean"},
					Outputs:             []brokercontracts.SourceParameter{uc05BooleanParameter("result")},
				}},
			}
			reply, _ := uc05RunValidOwner(t, "rust-feature-"+example.name, "Rust",
				[]brokercontracts.SourceGenerationUnit{stub, gate}, nil)
			want := []brokercontracts.SourceFile{
				{Path: "feature_gate/logic/adapter.rs", Contents: "pub fn adapter() -> bool {\n    unimplemented!()\n}\n"},
				{Path: "feature_gate/logic/gate.rs", Contents: "pub fn gate(left: bool, right: bool) -> bool {\n    " + example.expression + "\n}\n"},
			}
			if !slices.Equal(reply.Files, want) || !slices.Equal(reply.RemainingImplementation, []string{"feature_gate/logic/adapter.rs"}) ||
				reply.Incomplete || reply.ReplyLanguage == nil || *reply.ReplyLanguage != "Rust" {
				t.Fatalf("Rust reply = %#v, want exact complete-and-stub manifest %#v", reply, want)
			}
			uc05CheckRustFeatureGate(t, reply.Files, example.truth)
		})
	}
}

func rustFeatureGate(operator string) brokercontracts.SourceGenerationUnit {
	unit := uc05LogicUnit(operator)
	unit.QualifiedName = "feature_gate::logic::gate"
	unit.OwningNamespaces = []string{"feature_gate", "feature_gate::logic"}
	action := &unit.Declarations[0]
	action.Kind = "CalculationDefinition"
	action.RequiredDefinitions = []string{"ScalarValues::Boolean"}
	action.QualifiedName = unit.QualifiedName
	action.Body.Operands = []brokercontracts.SourceExpression{
		uc05Reference(action.QualifiedName + "::left"), uc05Reference(action.QualifiedName + "::right"),
	}
	return unit
}
