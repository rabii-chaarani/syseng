package verification_test

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05ScriptOwnerExactFeatureGate(t *testing.T) {
	for _, example := range []struct {
		language  string
		files     []brokercontracts.SourceFile
		remaining []string
	}{
		{"TypeScript", []brokercontracts.SourceFile{
			{Path: "feature_gate/app/use.ts", Contents: "import { ready } from \"../logic/ready.js\";\nexport function use(left: boolean, right: boolean): boolean {\n  return ready(left, right);\n}\n"},
			{Path: "feature_gate/logic/adapt.ts", Contents: "export function adapt(): boolean {\n  throw new Error(\"unimplemented\");\n}\n"},
			{Path: "feature_gate/logic/ready.ts", Contents: "export function ready(left: boolean, right: boolean): boolean {\n  return left && right;\n}\n"},
		}, []string{"feature_gate/logic/adapt.ts"}},
		{"JavaScript", []brokercontracts.SourceFile{
			{Path: "feature_gate/app/use.d.mts", Contents: "export declare function use(left: boolean, right: boolean): boolean;\n"},
			{Path: "feature_gate/app/use.mjs", Contents: "import { ready } from \"../logic/ready.mjs\";\nfunction use(left, right) {\n  return ready(left, right);\n}\nexport {\n  use\n};\n"},
			{Path: "feature_gate/logic/adapt.d.mts", Contents: "export declare function adapt(): boolean;\n"},
			{Path: "feature_gate/logic/adapt.mjs", Contents: "function adapt() {\n  throw new Error(\"unimplemented\");\n}\nexport {\n  adapt\n};\n"},
			{Path: "feature_gate/logic/ready.d.mts", Contents: "export declare function ready(left: boolean, right: boolean): boolean;\n"},
			{Path: "feature_gate/logic/ready.mjs", Contents: "function ready(left, right) {\n  return left && right;\n}\nexport {\n  ready\n};\n"},
		}, []string{"feature_gate/logic/adapt.d.mts", "feature_gate/logic/adapt.mjs"}},
	} {
		for _, behavior := range []struct {
			operator, expression, truth string
		}{
			{"and", "left && right", "[false,false,false,true]"},
			{"or", "left || right", "[false,true,true,true]"},
		} {
			t.Run(example.language+"/"+behavior.operator, func(t *testing.T) {
				units := uc05ScriptFeatureGate()
				units[2].Declarations[0].Body.Value = &behavior.operator
				reply, _ := uc05RunValidOwner(t, "script-exact-"+example.language+"-"+behavior.operator,
					example.language, units, nil)
				want := slices.Clone(example.files)
				for i := range want {
					want[i].Contents = strings.ReplaceAll(want[i].Contents, "left && right", behavior.expression)
				}
				slices.SortFunc(reply.Files, func(a, b brokercontracts.SourceFile) int { return cmp.Compare(a.Path, b.Path) })
				slices.Sort(reply.RemainingImplementation)
				if !slices.Equal(reply.Files, want) || !slices.Equal(reply.RemainingImplementation, example.remaining) ||
					reply.Incomplete || len(reply.Blockers) != 0 || reply.ReplyLanguage == nil || *reply.ReplyLanguage != example.language {
					t.Fatalf("script owner reply = %#v, want files %#v and remaining %v", reply, want, example.remaining)
				}
				uc05CheckScriptFeatureGate(t, example.language, reply.Files, behavior.truth)
			})
		}
	}
}

func uc05ScriptFeatureGate() []brokercontracts.SourceGenerationUnit {
	ready := uc05ScriptBooleanUnit("logic", "ready")
	operation := "and"
	ready.Declarations[0].Body = &brokercontracts.SourceExpression{Form: brokercontracts.SourceExpressionFormModelOperator,
		Value: &operation, TypeIdentity: "ScalarValues::Boolean", Operands: []brokercontracts.SourceExpression{
			uc05Reference(ready.QualifiedName + "::left"), uc05Reference(ready.QualifiedName + "::right"),
		}}
	consumer := uc05ScriptBooleanUnit("app", "use")
	consumer.Declarations[0].RequiredDefinitions = append(consumer.Declarations[0].RequiredDefinitions, ready.QualifiedName)
	consumer.Declarations[0].Body = &brokercontracts.SourceExpression{Form: brokercontracts.SourceExpressionFormQualifiedReference,
		Value: &ready.QualifiedName, TypeIdentity: "ScalarValues::Boolean", Operands: []brokercontracts.SourceExpression{
			uc05Reference(consumer.QualifiedName + "::left"), uc05Reference(consumer.QualifiedName + "::right"),
		}}
	adapter := uc05ScriptBooleanUnit("logic", "adapt")
	adapter.Declarations[0].Inputs = nil
	return []brokercontracts.SourceGenerationUnit{consumer, adapter, ready}
}

func uc05ScriptBooleanUnit(namespace, name string) brokercontracts.SourceGenerationUnit {
	qualified := "feature_gate::" + namespace + "::" + name
	return brokercontracts.SourceGenerationUnit{
		QualifiedName: qualified, OwningNamespaces: []string{"feature_gate", "feature_gate::" + namespace},
		Declarations: []brokercontracts.SourceDeclaration{{
			QualifiedName: qualified, Kind: "CalculationDefinition",
			Inputs:              []brokercontracts.SourceParameter{uc05BooleanParameter("left"), uc05BooleanParameter("right")},
			Outputs:             []brokercontracts.SourceParameter{uc05BooleanParameter("result")},
			RequiredDefinitions: []string{"ScalarValues::Boolean"},
		}},
	}
}
