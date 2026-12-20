package verification_test

import (
	"cmp"
	"slices"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05PortableBackendRetainsIndependentFiles(t *testing.T) {
	upper := uc05ScriptBooleanUnit("Logic", "first")
	lower := uc05ScriptBooleanUnit("logic", "second")
	reserved := uc05ScriptBooleanUnit("aux", "denied")
	unsafe := uc05ScriptBooleanUnit("../outside", "denied")
	module := uc05ScriptBooleanUnit("tree", "gate")
	nested := uc05ScriptBooleanUnit("tree::gate", "child")
	nested.OwningNamespaces = []string{"feature_gate", "feature_gate::tree", "feature_gate::tree::gate"}
	first := uc05ScriptBooleanUnit("approved", "ready")
	second := uc05ScriptBooleanUnit("independent", "ready")
	units := []brokercontracts.SourceGenerationUnit{upper, lower, reserved, unsafe, module, nested, first, second}
	for i := range units {
		literal := "true"
		decl := &units[i].Declarations[0]
		decl.Inputs = nil
		decl.Body = &brokercontracts.SourceExpression{
			Form: brokercontracts.SourceExpressionFormLiteral, Value: &literal, TypeIdentity: "ScalarValues::Boolean",
		}
	}
	affected := []string{upper.QualifiedName, lower.QualifiedName, reserved.QualifiedName, unsafe.QualifiedName, module.QualifiedName, nested.QualifiedName}
	slices.Sort(affected)
	for _, backend := range []struct {
		language   string
		extensions []string
	}{
		{"Rust", []string{".rs"}},
		{"TypeScript", []string{".ts"}},
		{"JavaScript", []string{".d.mts", ".mjs"}},
	} {
		t.Run(backend.language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "portable-"+backend.language, backend.language, units, nil)
			slices.Sort(reply.AffectedParts)
			if !reply.Incomplete || !slices.Equal(reply.AffectedParts, affected) {
				t.Fatalf("portable path problems lost scope: %#v, want affected %v", reply, affected)
			}
			var want []string
			for _, base := range []string{"feature_gate/approved/ready", "feature_gate/independent/ready"} {
				for _, extension := range backend.extensions {
					want = append(want, base+extension)
				}
			}
			slices.SortFunc(reply.Files, func(a, b brokercontracts.SourceFile) int { return cmp.Compare(a.Path, b.Path) })
			if len(reply.Files) != len(want) {
				t.Fatalf("portable path handling omitted or added files: %v, want %v", reply.Files, want)
			}
			for i, file := range reply.Files {
				if file.Path != want[i] || file.Contents == "" {
					t.Fatalf("portable backend emitted %#v instead of %q", file, want[i])
				}
			}
		})
	}
}
