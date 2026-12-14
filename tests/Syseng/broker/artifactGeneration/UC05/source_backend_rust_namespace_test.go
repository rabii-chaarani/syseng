package verification_test

import (
	"slices"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05RustOwnerCallsAnotherNamespace(t *testing.T) {
	units := uc05ScriptFeatureGate()
	consumer := &units[0]
	consumer.QualifiedName = "feature_gate::app::choose"
	consumer.Declarations[0].QualifiedName = consumer.QualifiedName
	consumer.Declarations[0].Body.Operands = []brokercontracts.SourceExpression{
		uc05Reference(consumer.QualifiedName + "::left"), uc05Reference(consumer.QualifiedName + "::right"),
	}
	reply, _ := uc05RunValidOwner(t, "rust-cross-namespace", "Rust", []brokercontracts.SourceGenerationUnit{*consumer, units[2]}, nil)
	var paths []string
	for _, file := range reply.Files {
		paths = append(paths, file.Path)
	}
	slices.Sort(paths)
	if !slices.Equal(paths, []string{"feature_gate/app/choose.rs", "feature_gate/logic/ready.rs"}) ||
		reply.Incomplete || len(reply.RemainingImplementation) != 0 || len(reply.Blockers) != 0 {
		t.Fatalf("Rust cross-namespace reply = %#v", reply)
	}
	uc05CheckRustCrate(t, reply.Files, "pub mod feature_gate { pub mod app { pub mod choose; } pub mod logic { pub mod ready; } }\n"+
		"#[test]\nfn qualified_call() {\n    use feature_gate::app::choose::choose;\n"+
		"    assert_eq!([choose(false,false), choose(false,true), choose(true,false), choose(true,true)], [false,false,false,true]);\n}\n")
}
