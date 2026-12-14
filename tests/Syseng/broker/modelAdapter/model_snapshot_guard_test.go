package modeladapter_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestLoadAndValidateRejectTempParentsInsideSnapshotBeforeCreating(t *testing.T) {
	for _, operation := range []contracts.ModelEvidenceOperation{
		contracts.ModelEvidenceOperationLoad,
		contracts.ModelEvidenceOperationValidate,
	} {
		t.Run(string(operation), func(t *testing.T) {
			scope := contracts.EvidenceScope{ProjectId: "temp-parent-project", SnapshotId: "snapshot-a"}
			root := writeEvidenceFixture(t, map[string]string{
				"model/system_model.sysml": "package Snapshot { item def Root; }\n",
			})
			t.Setenv("TMPDIR", root)
			fixed := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
			if err := os.Chtimes(root, fixed, fixed); err != nil {
				t.Fatal(err)
			}
			call := contracts.ModelEvidenceCall{
				Scope: scope, ModelEntry: "model/system_model.sysml", Operation: operation,
			}
			if operation == contracts.ModelEvidenceOperationValidate {
				call.Draft = []contracts.SourceFile{{Path: "model/system_model.sysml", Contents: "package Snapshot { item def Root; }\n"}}
			}
			result := runEvidenceCall(t, root, scope, call)
			if result.Blocker == nil || *result.Blocker == "" {
				t.Errorf("operation did not reject a temp parent inside the selected snapshot: %+v", result)
			}
			info, err := os.Stat(root)
			if err != nil {
				t.Fatal(err)
			}
			if !info.ModTime().Equal(fixed) {
				t.Fatalf("rejected operation changed the snapshot directory mtime: got %v want %v", info.ModTime(), fixed)
			}
		})
	}
}

func TestValidateRejectsDraftThatAliasesExistingStagedSource(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "staged-alias-project", SnapshotId: "snapshot-a"}
	root := writeEvidenceFixture(t, map[string]string{
		"model/system_model.sysml": "package Entry { item def Root; }\n",
		"model/peer.sysml":         "package Peer { item def Base; }\n",
	})
	tempParent := t.TempDir()
	t.Setenv("TMPDIR", tempParent)
	probeDir := filepath.Join(tempParent, "case-alias-probe")
	if err := os.Mkdir(probeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(probeDir)
	lower := filepath.Join(probeDir, "peer.sysml")
	upper := filepath.Join(probeDir, "PEER.sysml")
	if err := os.WriteFile(lower, []byte("source"), 0o600); err != nil {
		t.Fatal(err)
	}
	lowerInfo, err := os.Stat(lower)
	if err != nil {
		t.Fatal(err)
	}
	probe, err := os.OpenFile(upper, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		if closeErr := probe.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		upperInfo, statErr := os.Stat(upper)
		if statErr != nil || os.SameFile(lowerInfo, upperInfo) {
			t.Fatalf("case-distinct paths unexpectedly identify the same file: statErr=%v", statErr)
		}
		t.Skip("temporary filesystem is case-sensitive; these paths are distinct staged destinations")
	}
	if !os.IsExist(err) {
		t.Fatalf("probe case-equivalent path: %v", err)
	}
	upperInfo, err := os.Stat(upper)
	if err != nil || !os.SameFile(lowerInfo, upperInfo) {
		t.Fatalf("case-equivalent paths did not resolve to the same file: statErr=%v", err)
	}
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationValidate,
		Draft: []contracts.SourceFile{{Path: "model/PEER.sysml", Contents: "package Replacement { item def Base; }\n"}},
	})
	if result.Blocker == nil || *result.Blocker != "draft contains duplicate staged destination" {
		t.Fatalf("draft alias was not rejected before it replaced the staged source: %+v", result)
	}
}

func TestLoadProjectsExplicitAboutMetadataWithStandardAnnotationRow(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "explicit-metadata-project", SnapshotId: "snapshot-a"}
	root := writeEvidenceFixture(t, map[string]string{
		"model/system_model.sysml": `package SysengPlanningMetadata {
    private import ScalarValues::String;
    metadata def TaskOutcome { attribute outcome : String; }
}
package MetadataFixture {
    private import SysengPlanningMetadata::TaskOutcome;
    item def A;
    metadata : TaskOutcome about A { :>> outcome = "a completed task"; }
}
`,
	})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
	})
	if result.Blocker != nil || result.Resolved == nil {
		if result.Blocker != nil {
			t.Fatalf("explicit-about metadata fixture did not load: %s", *result.Blocker)
		}
		t.Fatalf("explicit-about metadata fixture did not load: %+v", result)
	}
	for _, annotation := range result.Resolved.TextAnnotations {
		if annotation.SourceElement == "MetadataFixture::A" && annotation.MetadataDefinition == "SysengPlanningMetadata::TaskOutcome" && annotation.FieldName == "outcome" && annotation.TextValue == "a completed task" {
			return
		}
	}
	t.Fatalf("explicit-about text metadata was omitted from resolved evidence: %+v", result.Resolved.TextAnnotations)
}
