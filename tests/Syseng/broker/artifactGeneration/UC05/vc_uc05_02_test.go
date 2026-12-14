package verification_test

import (
	"cmp"
	"slices"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05AdditionalBackendScopes(t *testing.T) {
	gap := brokercontracts.SourceGenerationUnit{
		QualifiedName: "feature_gate::logic::dependent", OwningNamespaces: []string{"feature_gate", "feature_gate::logic"},
		UnresolvedDependencies: []string{"feature_gate::Protocol"},
	}
	fixture := uc05ScriptFeatureGate()
	stub, ready := fixture[1], fixture[2]
	expectedStubs := map[string][]brokercontracts.SourceFile{
		"Rust":       {{Path: "feature_gate/logic/adapt.rs", Contents: "pub fn adapt() -> bool {\n    unimplemented!()\n}\n"}},
		"TypeScript": {{Path: "feature_gate/logic/adapt.ts", Contents: "export function adapt(): boolean {\n  throw new Error(\"unimplemented\");\n}\n"}},
		"JavaScript": {
			{Path: "feature_gate/logic/adapt.d.mts", Contents: "export declare function adapt(): boolean;\n"},
			{Path: "feature_gate/logic/adapt.mjs", Contents: "function adapt() {\n  throw new Error(\"unimplemented\");\n}\nexport {\n  adapt\n};\n"},
		},
	}
	for _, backend := range []struct {
		language string
		working  brokercontracts.SourceGenerationUnit
		files    []brokercontracts.SourceFile
	}{
		{"Rust", rustFeatureGate("and"), []brokercontracts.SourceFile{{
			Path: "feature_gate/logic/gate.rs", Contents: "pub fn gate(left: bool, right: bool) -> bool {\n    left && right\n}\n",
		}}},
		{"TypeScript", ready, []brokercontracts.SourceFile{{
			Path: "feature_gate/logic/ready.ts", Contents: "export function ready(left: boolean, right: boolean): boolean {\n  return left && right;\n}\n",
		}}},
		{"JavaScript", ready, []brokercontracts.SourceFile{
			{Path: "feature_gate/logic/ready.d.mts", Contents: "export declare function ready(left: boolean, right: boolean): boolean;\n"},
			{Path: "feature_gate/logic/ready.mjs", Contents: "function ready(left, right) {\n  return left && right;\n}\nexport {\n  ready\n};\n"},
		}},
	} {
		t.Run(backend.language, func(t *testing.T) {
			t.Run("mixed", func(t *testing.T) {
				reply, _ := uc05RunValidOwner(t, "mixed-"+backend.language, backend.language,
					[]brokercontracts.SourceGenerationUnit{gap, backend.working, stub}, nil)
				slices.SortFunc(reply.Files, func(a, b brokercontracts.SourceFile) int { return cmp.Compare(a.Path, b.Path) })
				stubs := expectedStubs[backend.language]
				expected := append(slices.Clone(stubs), backend.files...)
				remaining := make([]string, 0, len(stubs))
				for _, artifact := range stubs {
					remaining = append(remaining, artifact.Path)
				}
				slices.Sort(reply.RemainingImplementation)
				if !slices.Equal(reply.Files, expected) || !reply.Incomplete || len(reply.Blockers) != 0 ||
					!slices.Equal(reply.AffectedParts, []string{gap.QualifiedName}) ||
					!slices.Equal(reply.UnresolvedDependencies, gap.UnresolvedDependencies) ||
					!slices.Equal(reply.RemainingImplementation, remaining) || reply.ReplyLanguage == nil || *reply.ReplyLanguage != backend.language {
					t.Fatalf("mixed backend reply = %#v", reply)
				}
			})
			t.Run("blocked", func(t *testing.T) {
				reply, _ := uc05RunValidOwner(t, "blocked-"+backend.language, backend.language, []brokercontracts.SourceGenerationUnit{gap}, nil)
				if len(reply.Files) != 0 || len(reply.ReturnedFiles) != 0 || len(reply.RemainingImplementation) != 0 ||
					reply.Incomplete || reply.ReplyLanguage != nil || !slices.Equal(reply.Blockers, []string{"model gaps"}) ||
					!slices.Equal(reply.AffectedParts, []string{gap.QualifiedName}) || !slices.Equal(reply.UnresolvedDependencies, gap.UnresolvedDependencies) {
					t.Fatalf("blocked backend reply = %#v", reply)
				}
			})
			t.Run("empty", func(t *testing.T) {
				reply, _ := uc05RunValidOwner(t, "empty-"+backend.language, backend.language, nil, nil)
				if len(reply.Files) != 0 || len(reply.ReturnedFiles) != 0 || len(reply.RemainingImplementation) != 0 ||
					reply.Incomplete || reply.ReplyLanguage != nil || !slices.Equal(reply.Blockers, []string{"empty generation scope"}) ||
					len(reply.AffectedParts) != 0 || len(reply.UnresolvedDependencies) != 0 {
					t.Fatalf("empty backend reply = %#v", reply)
				}
			})
		})
	}
}
