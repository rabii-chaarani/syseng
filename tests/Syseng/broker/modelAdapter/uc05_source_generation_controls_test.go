package modeladapter_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestInspectSourceGenerationRejectsInvalidScopeEntryAndExchange(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-control", SnapshotId: "snapshot-control"}
	root := writeEvidenceFixture(t, map[string]string{"model/root.sysml": "package Entry { item def Root; }\n"})
	for _, test := range []struct {
		name string
		edit func(*contracts.ModelEvidenceCall)
	}{
		{name: "missing exchange", edit: func(call *contracts.ModelEvidenceCall) { call.Exchange = nil }},
		{name: "missing invocation", edit: func(call *contracts.ModelEvidenceCall) { call.Exchange.InvocationId = "" }},
		{name: "missing request", edit: func(call *contracts.ModelEvidenceCall) { call.Exchange.RequestId = "" }},
		{name: "wrong scope", edit: func(call *contracts.ModelEvidenceCall) { call.Scope.SnapshotId = "other-snapshot" }},
		{name: "empty entry", edit: func(call *contracts.ModelEvidenceCall) { call.ModelEntry = "" }},
		{name: "noncanonical entry", edit: func(call *contracts.ModelEvidenceCall) { call.ModelEntry = "model/./root.sysml" }},
		{name: "path traversal", edit: func(call *contracts.ModelEvidenceCall) { call.ModelEntry = "../outside.sysml" }},
		{name: "absolute entry", edit: func(call *contracts.ModelEvidenceCall) { call.ModelEntry = filepath.Join(root, "model", "root.sysml") }},
		{name: "missing entry", edit: func(call *contracts.ModelEvidenceCall) { call.ModelEntry = "model/missing.sysml" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			call := contracts.ModelEvidenceCall{
				Scope: scope, ModelEntry: "model/root.sysml", Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
				Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-control", RequestId: "scope"},
			}
			test.edit(&call)
			result := runEvidenceCall(t, root, scope, call)
			assertUC05SourceGenerationRefused(t, result, call.Scope)
		})
	}
}

func TestInspectSourceGenerationReturnsEmptyReceiptForReadableEmptyModel(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-empty", SnapshotId: "snapshot-empty"}
	root := writeEvidenceFixture(t, map[string]string{"model/root.sysml": ""})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/root.sysml", Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
		Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-empty", RequestId: "inspect"},
	})
	if result.Scope != scope || result.Blocker != nil || result.SourceGenerationReadFailure != nil ||
		result.SourceGeneration == nil || result.SourceGeneration.Selection != (contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/root.sysml"}) ||
		len(result.SourceGeneration.Units) != 0 {
		t.Fatalf("readable empty model did not return an empty receipt: %+v", result)
	}
}

func TestInspectSourceGenerationPreservesExplicitUnboundedMultiplicity(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-multiplicity", SnapshotId: "snapshot-multiplicity"}
	root := writeEvidenceFixture(t, map[string]string{
		"model/system_model.sysml": `package MultiplicityFixture {
    private import ScalarValues::Boolean;
    calc def Evaluate {
        in attribute left : Boolean;
        in attribute remaining : Boolean[0..*] ordered;
        out attribute result : Boolean = left;
    }
}
`,
	})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
		Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-multiplicity", RequestId: "inspect"},
	})
	if result.Blocker != nil || result.SourceGeneration == nil || len(result.SourceGeneration.Units) != 1 ||
		len(result.SourceGeneration.Units[0].Declarations) != 1 {
		reason := ""
		if result.Blocker != nil {
			reason = *result.Blocker
		}
		t.Fatalf("explicit unbounded source signature did not project: blocker=%q result=%+v", reason, result)
	}
	inputs := result.SourceGeneration.Units[0].Declarations[0].Inputs
	if len(inputs) != 2 || inputs[0].Name != "left" || inputs[0].Lower != 1 || inputs[0].Upper == nil ||
		*inputs[0].Upper != 1 || inputs[0].IsOrdered || !inputs[0].IsUnique ||
		inputs[1].Name != "remaining" || inputs[1].Lower != 0 || inputs[1].Upper != nil ||
		!inputs[1].IsOrdered || !inputs[1].IsUnique {
		t.Fatalf("source multiplicity/order flags = %+v", inputs)
	}
}

func TestInspectSourceGenerationDistinguishesEntryReadFailureFromExportFailure(t *testing.T) {
	t.Run("confined unreadable entry", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can bypass mode-bit read denial")
		}
		scope := contracts.EvidenceScope{ProjectId: "uc05-read-failure", SnapshotId: "snapshot-read-failure"}
		root := writeEvidenceFixture(t, map[string]string{"model/root.sysml": "package Entry { item def Root; }\n"})
		entry := filepath.Join(root, "model", "root.sysml")
		if err := os.Chmod(entry, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(entry, 0o600) })

		result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
			Scope: scope, ModelEntry: "model/root.sysml", Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
			Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-read-failure", RequestId: "inspect"},
		})
		if result.Scope != scope || result.Blocker != nil || result.SourceGeneration != nil ||
			result.SourceGenerationReadFailure == nil || result.SourceGenerationReadFailure.Scope != scope ||
			!strings.Contains(result.SourceGenerationReadFailure.Reason, "read confined model entry") {
			t.Fatalf("verified confined read failure was not typed: %+v", result)
		}
	})

	t.Run("OpenSysML validation failure", func(t *testing.T) {
		scope := contracts.EvidenceScope{ProjectId: "uc05-export-failure", SnapshotId: "snapshot-export-failure"}
		root := writeEvidenceFixture(t, map[string]string{
			"model/root.sysml": "package Entry { item def Root; dependency Broken from Root to Missing::Base; }\n",
		})
		result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
			Scope: scope, ModelEntry: "model/root.sysml", Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
			Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-export-failure", RequestId: "inspect"},
		})
		if result.Scope != scope || result.Blocker == nil || *result.Blocker == "" ||
			result.SourceGeneration != nil || result.SourceGenerationReadFailure != nil {
			t.Fatalf("OpenSysML validation failure was not kept separate from a verified entry read failure: %+v", result)
		}
	})
	t.Run("OpenSysML export failure", func(t *testing.T) {
		scope := contracts.EvidenceScope{ProjectId: "uc05-conversion-failure", SnapshotId: "snapshot-conversion-failure"}
		root := writeEvidenceFixture(t, map[string]string{
			"model/root.sysml":  "package Shared { calc def F; }\n",
			"model/other.sysml": "package Shared { calc def G; }\n",
		})
		result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
			Scope: scope, ModelEntry: "model/root.sysml", Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
			Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-conversion-failure", RequestId: "inspect"},
		})
		if result.Scope != scope || result.Blocker == nil || !strings.Contains(*result.Blocker, "OpenSysML resolved export") ||
			result.SourceGeneration != nil || result.SourceGenerationReadFailure != nil {
			t.Fatalf("OpenSysML conversion failure was not kept separate from a verified entry read failure: %+v", result)
		}
	})
}

func TestInspectSourceGenerationProjectsActionSignatureWithoutInventingBody(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "uc05-action-signature", SnapshotId: "snapshot-action-signature"}
	root := writeEvidenceFixture(t, map[string]string{"model/system_model.sysml": scenarioExecutionModel})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationInspectSourceGeneration,
		Exchange: &contracts.EvidenceExchange{InvocationId: "uc05-action-signature", RequestId: "inspect"},
	})
	if result.Blocker != nil || result.SourceGeneration == nil || len(result.SourceGeneration.Units) != 1 {
		t.Fatalf("ActionDefinition signature did not produce one attributed source unit: %+v", result)
	}
	unit := result.SourceGeneration.Units[0]
	if unit.QualifiedName != "ScenarioExecutionFixture::Drive" || len(unit.Declarations) != 1 {
		t.Fatalf("ActionDefinition unit identity/cardinality = %+v", unit)
	}
	declaration := unit.Declarations[0]
	if declaration.Kind != "ActionDefinition" || declaration.Body != nil || len(declaration.Inputs) != 2 ||
		declaration.Inputs[0].Name != "left" || declaration.Inputs[1].Name != "right" ||
		len(declaration.Outputs) != 1 || declaration.Outputs[0].Name != "combined" ||
		!slices.Contains(unit.Gaps, "ActionDefinition behavior is imperative and is not represented by a source expression") {
		t.Fatalf("ActionDefinition lost its signature or fabricated an expression body: unit=%+v declaration=%+v", unit, declaration)
	}
}

func assertUC05SourceGenerationRefused(t *testing.T, result contracts.ModelEvidenceResult, scope contracts.EvidenceScope) {
	t.Helper()
	if result.Scope != scope || result.Blocker == nil || *result.Blocker == "" ||
		result.SourceGeneration != nil || result.SourceGenerationReadFailure != nil {
		t.Fatalf("invalid scope, entry, or exchange returned source facts: %+v", result)
	}
}
