package verification_test

import (
	"reflect"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestVCUC0503CorrectedRust(t *testing.T) {
	if !t.Run("unusable-target", func(t *testing.T) {
		reply, _ := uc05RunValidOwner(t, "vc-uc05-03-unusable", "unknown",
			[]brokercontracts.SourceGenerationUnit{uc05LogicUnit("and")}, nil)
		if len(reply.Files) != 0 || len(reply.ReturnedFiles) != 0 || reply.ReplyLanguage != nil {
			t.Fatalf("unusable target reply = %#v, want no files or reply language", reply)
		}
		if !reflect.DeepEqual(reply.Blockers, modelvalue.List[string]{"unusable target language"}) {
			t.Fatalf("unusable target blockers = %q, want unusable target language", reply.Blockers)
		}
	}) {
		return
	}

	t.Run("corrected-rust", func(t *testing.T) {
		main := brokercontracts.SourceGenerationUnit{
			QualifiedName: "SysengModel::Main",
			Declarations: modelvalue.List[brokercontracts.SourceDeclaration]{{
				QualifiedName: "SysengModel::Main::main",
				Kind:          "ActionDefinition",
			}},
		}
		reply, _ := uc05RunValidOwner(t, "vc-uc05-03-corrected", "Rust",
			[]brokercontracts.SourceGenerationUnit{main}, nil)
		wantFiles := modelvalue.List[brokercontracts.SourceFile]{
			{Path: "main.rs", Contents: "fn main() {}\n"},
		}
		if !reflect.DeepEqual(reply.Files, wantFiles) || !reflect.DeepEqual(reply.ReturnedFiles, modelvalue.List[string]{"main.rs"}) {
			t.Fatalf("corrected Rust files = %#v, returned paths = %q, want %#v", reply.Files, reply.ReturnedFiles, wantFiles)
		}
		if reply.ReplyLanguage == nil || *reply.ReplyLanguage != "Rust" || reply.Incomplete {
			t.Fatalf("corrected reply = %#v, want a complete Rust result", reply)
		}
		if len(reply.Blockers) != 0 || len(reply.RemainingImplementation) != 0 ||
			len(reply.AffectedParts) != 0 || len(reply.UnresolvedDependencies) != 0 {
			t.Fatalf("corrected reply = %#v, want no blockers, remaining work, affected parts, or unresolved dependencies", reply)
		}
	})
}
