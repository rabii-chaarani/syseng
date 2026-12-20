package verification_test

import (
	"slices"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC05SourceGenerationOwnerUsesChangedModelBehavior(t *testing.T) {
	reply, _ := uc05RunValidOwner(t, "changed-behavior", "Go",
		[]brokercontracts.SourceGenerationUnit{uc05LogicUnit("or"), uc05ClientUnit()}, []string{"Client", "Logic"})
	if got := uc05CompileAndRun(t, reply.Files); got != "false true true true\n" {
		t.Fatalf("generated Go behavior = %q, want OR truth table", got)
	}
}

func TestUC05SourceGenerationOwnerReportsGenerationGaps(t *testing.T) {
	gap := brokercontracts.SourceGenerationUnit{
		QualifiedName:          "SysengModel::Logic::Broken",
		OwningNamespaces:       modelvalue.List[string]{"Logic"},
		UnresolvedDependencies: modelvalue.List[string]{"SysengModel::Missing"},
	}
	adapter := dependentUC05Unit("Adapter", "")
	adapter.Declarations[0].Body = nil
	stubFile := brokercontracts.SourceFile{
		Path: "Logic/Adapter.go", Contents: "package logic\n\nfunc RunAdapter() bool {\n\treturn false\n}\n",
	}
	workingFile := brokercontracts.SourceFile{
		Path: "Logic/Gate.go", Contents: "package logic\n\nfunc Ready(left bool, right bool) bool {\n\treturn left && right\n}\n",
	}

	t.Run("mixed-supported-and-blocked", func(t *testing.T) {
		units := []brokercontracts.SourceGenerationUnit{adapter, gap, uc05LogicUnit("and")}
		reply, _ := uc05RunValidOwner(t, "mixed", "Go", units, nil)
		wantFiles := modelvalue.List[brokercontracts.SourceFile]{stubFile, workingFile}
		if !slices.Equal(reply.Files, wantFiles) || !reply.Incomplete ||
			!slices.Equal(reply.RemainingImplementation, []string{stubFile.Path}) ||
			!slices.Equal(reply.AffectedParts, []string{gap.QualifiedName}) ||
			!slices.Equal(reply.UnresolvedDependencies, gap.UnresolvedDependencies) {
			t.Fatalf("mixed generation reply = %#v, want the working file, stub, and blocked-part diagnostics", reply)
		}
	})

	t.Run("stub-retains-remaining-work", func(t *testing.T) {
		reply, _ := uc05RunValidOwner(t, "stub", "Go", []brokercontracts.SourceGenerationUnit{adapter}, nil)
		if !slices.Equal(reply.Files, []brokercontracts.SourceFile{stubFile}) || reply.Incomplete ||
			!slices.Equal(reply.RemainingImplementation, []string{stubFile.Path}) {
			t.Fatalf("stub generation reply = %#v, want the declared stub and remaining work", reply)
		}
	})

	for _, test := range []struct {
		name, language, blocker string
		units                   []brokercontracts.SourceGenerationUnit
		affected, unresolved    modelvalue.List[string]
	}{
		{"all-blocked", "Go", "model gaps", []brokercontracts.SourceGenerationUnit{gap},
			modelvalue.List[string]{gap.QualifiedName}, gap.UnresolvedDependencies},
		{"empty", "Go", "empty generation scope", nil, nil, nil},
		{"unusable-target", "unknown", "unusable target language", []brokercontracts.SourceGenerationUnit{uc05LogicUnit("and")}, nil, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "invocation-"+test.name, test.language, test.units, nil)
			if len(reply.Files) != 0 || len(reply.ReturnedFiles) != 0 || len(reply.RemainingImplementation) != 0 ||
				reply.Incomplete || reply.ReplyLanguage != nil ||
				!slices.Equal(reply.AffectedParts, test.affected) || !slices.Equal(reply.UnresolvedDependencies, test.unresolved) ||
				!slices.Equal(reply.Blockers, []string{test.blocker}) {
				t.Fatalf("zero-file reply = %#v, want blocker %q and exact diagnostics", reply, test.blocker)
			}
		})
	}
}
