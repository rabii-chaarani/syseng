package modeladapter_test

import (
	"slices"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestInspectStructureProjectsQualifiedOpenSysMLEvidence(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	root := writeEvidenceFixture(t, map[string]string{
		"model/system.sysml": `package Plant {
    private import ScalarValues::*;
    port def Wire;
    part def Motor;
    part def BasePump {
        attribute description : String = "inherited pump base";
        part motor : Motor;
        port power : Wire;
    }
    part def Pump :> BasePump {
        attribute folders : String[*] = ("src", "tests");
        attribute modules : String[*] = ();
    }
    part def Empty {
        attribute folders : String[*] = ();
        attribute modules : String[*] = ();
    }
    part def Unresolved {
        attribute folders : String[*] = configuredFolders;
        attribute configuredFolders : String[*] = ("maybe",);
    }
    dependency from Pump to Motor;
    dependency from Pump to Other::Motor;
}
package Other {
    part def Motor;
}
`,
	})
	scope := contracts.EvidenceScope{ProjectId: "structure-project", SnapshotId: "structure-snapshot"}
	exchangeID := contracts.EvidenceExchange{InvocationId: "structure-invocation", RequestId: "structure-request"}
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, Exchange: &exchangeID, ModelEntry: "model/system.sysml", Operation: contracts.ModelEvidenceOperationInspectStructure,
	})
	if result.Scope != scope || result.Blocker != nil || result.SubmittedModel == nil {
		blocker := "<none>"
		if result.Blocker != nil {
			blocker = *result.Blocker
		}
		t.Fatalf("OpenSysML structure inspection returned no model evidence: scope=%+v blocker=%q submitted=%+v", result.Scope, blocker, result.SubmittedModel)
	}
	if result.Exchange == nil || result.Exchange == &exchangeID || *result.Exchange != exchangeID {
		t.Fatalf("structure inspection did not echo an independent exact exchange: %+v", result.Exchange)
	}
	model := result.SubmittedModel
	if !model.Readable {
		t.Fatal("OpenSysML structure inspection marked a readable model unreadable")
	}
	wantKeys := []string{"Other::Motor", "Plant::BasePump", "Plant::Empty", "Plant::Motor", "Plant::Pump", "Plant::Unresolved"}
	if got := structureSelectionKeys(model.Components); !slices.Equal(got, wantKeys) {
		t.Fatalf("qualified part definition keys = %v, want %v", got, wantKeys)
	}
	if slices.Contains(structureSelectionKeys(model.Components), "Motor") || slices.Contains(structureSelectionKeys(model.Components), "Pump") {
		t.Fatalf("structure inspection returned ambiguous or noncanonical short keys: %v", structureSelectionKeys(model.Components))
	}
	basePump, ok := structureComponent(model.Components, "Plant::BasePump")
	if !ok {
		t.Fatal("qualified Plant::BasePump evidence is missing")
	}
	assertStructureCategory(t, "missing folders attribute", basePump.Folders, false, []string{})
	assertStructureCategory(t, "missing modules attribute", basePump.Modules, false, []string{})

	pump, ok := structureComponent(model.Components, "Plant::Pump")
	if !ok {
		t.Fatal("qualified Plant::Pump evidence is missing")
	}
	assertStructureCategory(t, "folders", pump.Folders, true, []string{"src", "tests"})
	assertStructureCategory(t, "modules", pump.Modules, true, []string{})
	assertStructureCategory(t, "inherited internal parts", pump.InternalParts, true, []string{"motor"})
	assertStructureCategory(t, "inherited interfaces", pump.Interfaces, true, []string{"power"})
	assertStructureCategory(t, "qualified dependencies", pump.Dependencies, true, []string{"Other::Motor", "Plant::Motor"})

	empty, ok := structureComponent(model.Components, "Plant::Empty")
	if !ok {
		t.Fatal("qualified Plant::Empty evidence is missing")
	}
	assertStructureCategory(t, "known empty folders", empty.Folders, true, []string{})
	assertStructureCategory(t, "known empty modules", empty.Modules, true, []string{})
	assertStructureCategory(t, "empty internal parts", empty.InternalParts, true, []string{})
	assertStructureCategory(t, "empty interfaces", empty.Interfaces, true, []string{})
	assertStructureCategory(t, "empty dependencies", empty.Dependencies, true, []string{})

	unresolved, ok := structureComponent(model.Components, "Plant::Unresolved")
	if !ok {
		t.Fatal("qualified Plant::Unresolved evidence is missing")
	}
	assertStructureCategory(t, "nonliteral folders", unresolved.Folders, false, []string{})
	assertStructureCategory(t, "missing modules attribute", unresolved.Modules, false, []string{})
}

func structureSelectionKeys(components []contracts.ComponentEvidence) []string {
	keys := make([]string, 0, len(components))
	for _, component := range components {
		keys = append(keys, component.SelectionKey)
	}
	return keys
}

func structureComponent(components []contracts.ComponentEvidence, key string) (contracts.ComponentEvidence, bool) {
	for _, component := range components {
		if component.SelectionKey == key {
			return component, true
		}
	}
	return contracts.ComponentEvidence{}, false
}

func assertStructureCategory(t *testing.T, name string, got contracts.CategoryEvidence, complete bool, entries []string) {
	t.Helper()
	if got.Complete != complete || !slices.Equal(got.Entries, entries) {
		t.Fatalf("%s evidence = %+v, want complete=%t entries=%v", name, got, complete, entries)
	}
}

func TestInspectStructureRequiresSetupFlagAndExactScope(t *testing.T) {
	root := writeEvidenceFixture(t, map[string]string{"model/system.sysml": "package Structure { part def Pump; }\n"})
	scope := contracts.EvidenceScope{ProjectId: "structure-project", SnapshotId: "structure-snapshot"}
	exchangeID := contracts.EvidenceExchange{InvocationId: "structure-invocation", RequestId: "structure-request"}
	call := contracts.ModelEvidenceCall{
		Scope: scope, Exchange: &exchangeID, ModelEntry: "model/system.sysml", Operation: contracts.ModelEvidenceOperationInspectStructure,
	}

	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "")
	disabled := runEvidenceCall(t, root, scope, call)
	if disabled.Blocker == nil || *disabled.Blocker != "component structure inspection disabled by configuration" || disabled.SubmittedModel != nil {
		t.Fatalf("disabled structure inspection returned unexpected evidence: %+v", disabled)
	}
	if disabled.Exchange == nil || disabled.Exchange == &exchangeID || *disabled.Exchange != exchangeID {
		t.Fatalf("disabled structure inspection did not echo the exact exchange: %+v", disabled.Exchange)
	}

	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	wrongScope := call
	wrongScope.Scope.SnapshotId = "other-snapshot"
	blocked := runEvidenceCall(t, root, scope, wrongScope)
	if blocked.Blocker == nil || blocked.SubmittedModel != nil || blocked.Scope != wrongScope.Scope {
		t.Fatalf("mismatched scope returned structure evidence: %+v", blocked)
	}
	if blocked.Exchange == nil || blocked.Exchange == &exchangeID || *blocked.Exchange != exchangeID {
		t.Fatalf("mismatched scope did not echo the exact exchange: %+v", blocked.Exchange)
	}

	wrongEntry := call
	wrongEntry.ModelEntry = "MODEL/SYSTEM.SYSML"
	noncanonical := runEvidenceCall(t, root, scope, wrongEntry)
	if noncanonical.Blocker == nil || noncanonical.SubmittedModel != nil || noncanonical.Scope != scope {
		t.Fatalf("noncanonical model entry returned structure evidence: %+v", noncanonical)
	}

	incompleteExchange := call
	incompleteExchange.Exchange = &contracts.EvidenceExchange{InvocationId: exchangeID.InvocationId}
	unbound := runEvidenceCall(t, root, scope, incompleteExchange)
	if unbound.Blocker == nil || unbound.SubmittedModel != nil || unbound.Scope != scope {
		t.Fatalf("incomplete exchange returned structure evidence: %+v", unbound)
	}
}
