package verification_test

import (
	"reflect"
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
	t.Run("mixed-supported-and-blocked", func(t *testing.T) {
		reply, _ := uc05RunValidOwner(t, "mixed", "Go", []brokercontracts.SourceGenerationUnit{gap, uc05LogicUnit("and")}, nil)
		if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" || !reply.Incomplete ||
			!reflect.DeepEqual(reply.AffectedParts, modelvalue.List[string]{gap.QualifiedName}) ||
			!reflect.DeepEqual(reply.UnresolvedDependencies, gap.UnresolvedDependencies) {
			t.Fatalf("mixed generation reply = %#v", reply)
		}
	})
	t.Run("stub-retains-remaining-work", func(t *testing.T) {
		stub := uc05LogicUnit("and")
		stub.Declarations[0].Body = nil
		reply, _ := uc05RunValidOwner(t, "stub", "Go", []brokercontracts.SourceGenerationUnit{stub}, nil)
		if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" ||
			!reflect.DeepEqual(reply.RemainingImplementation, modelvalue.List[string]{"Logic/Gate.go"}) {
			t.Fatalf("stub generation reply = %#v", reply)
		}
	})
	for _, test := range []struct {
		name, language, blocker string
		units                   []brokercontracts.SourceGenerationUnit
	}{
		{"all-blocked", "Go", "model gaps", []brokercontracts.SourceGenerationUnit{gap}},
		{"empty", "Go", "empty generation scope", nil},
		{"unusable-target", "unknown", "unusable target language", []brokercontracts.SourceGenerationUnit{uc05LogicUnit("and")}},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "invocation-"+test.name, test.language, test.units, nil)
			if len(reply.Files) != 0 || !reflect.DeepEqual(reply.Blockers, modelvalue.List[string]{test.blocker}) {
				t.Fatalf("zero-file reply = %#v, want blocker %q", reply, test.blocker)
			}
		})
	}
}
