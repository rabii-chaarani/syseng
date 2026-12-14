package modeladapter_test

import (
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestInspectSourceGenerationOmitsIncompleteSignature(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-partial-signature", SnapshotId: "snapshot-partial-signature"}
	const entry = "model/root.sysml"
	root := writeEvidenceFixture(t, map[string]string{entry: `package Example {
    private import ScalarValues::Boolean;
    calc def F {
        in attribute good : Boolean;
        in attribute : Boolean;
        return attribute result : Boolean = good;
    }
}`})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: entry, Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
		Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-partial-signature", RequestId: "inspect"},
	})
	if result.Blocker != nil || result.SourceGeneration == nil || len(result.SourceGeneration.Units) != 1 {
		t.Fatalf("OpenSysML did not return an attributable source unit: blocker=%v receipt=%+v", result.Blocker, result.SourceGeneration)
	}
	unit := result.SourceGeneration.Units[0]
	if unit.QualifiedName != "Example::F" || len(unit.Declarations) != 0 || !strings.Contains(strings.Join(unit.Gaps, "\n"), "parameter identity") {
		t.Fatalf("expected a declaration gap without a fabricated smaller signature, got %+v", unit)
	}
}
