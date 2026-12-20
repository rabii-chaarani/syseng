package modeladapter_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
)

func TestValidateRejectsDraftWhoseReplacementPeerIsUnresolved(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "overlay-project", SnapshotId: "snapshot-a"}
	root := writeEvidenceFixture(t, map[string]string{
		"model/system_model.sysml": "package Entry { item def Root; dependency PeerLink from Root to Peer::Base; }\n",
		"model/peer.sysml":         "package Peer { item def Base; }\n",
	})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationValidate,
		Draft: []contracts.SourceFile{{Path: "model/peer.sysml", Contents: "package Replacement { item def Base; }\n"}},
	})
	if result.Blocker == nil && (result.Diagnostics == nil || len(result.Diagnostics.Entries) == 0) {
		t.Fatalf("validation accepted a replacement that removed the referenced peer: %+v", result)
	}
	if result.Diagnostics != nil {
		found := false
		for _, diagnostic := range result.Diagnostics.Entries {
			if strings.Contains(diagnostic.Text, "Peer::Base") {
				found = true
			}
		}
		if !found {
			t.Fatalf("validation failed for a reason other than the removed peer: %+v", result.Diagnostics)
		}
	}
	if got, err := os.ReadFile(filepath.Join(root, "model/peer.sysml")); err != nil || string(got) != "package Peer { item def Base; }\n" {
		t.Fatalf("validation changed the selected snapshot: content=%q err=%v", got, err)
	}
}

func TestLoadBlocksConvertedEvidenceWithUnresolvedReferences(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "unresolved-project", SnapshotId: "snapshot-a"}
	root := writeEvidenceFixture(t, map[string]string{
		"model/system_model.sysml": "package Unresolved { item def Root; dependency PeerLink from Root to Missing::Base; }\n",
	})
	result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
	})
	if result.Scope != scope || result.Blocker == nil || *result.Blocker == "" || result.Resolved != nil {
		t.Fatalf("unresolved model returned typed evidence instead of a scoped blocker: %+v", result)
	}
}

func TestLoadProjectsTextMetadataAndAcceptsAnEmptyModel(t *testing.T) {
	t.Run("text metadata", func(t *testing.T) {
		scope := contracts.EvidenceScope{ProjectId: "metadata-project", SnapshotId: "snapshot-a"}
		root := writeEvidenceFixture(t, map[string]string{
			"model/system_model.sysml": "package SysengPlanningMetadata { private import ScalarValues::String; metadata def TaskOutcome { attribute outcome : String; } }\n" +
				"package MetadataFixture { private import SysengPlanningMetadata::TaskOutcome; @TaskOutcome { outcome = \"The task completed\"; } }\n",
		})
		result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
			Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
		})
		if result.Blocker != nil || result.Resolved == nil {
			t.Fatalf("valid text metadata fixture did not load: %+v", result)
		}
		for _, annotation := range result.Resolved.TextAnnotations {
			if annotation.SourceElement == "MetadataFixture" && annotation.MetadataDefinition == "SysengPlanningMetadata::TaskOutcome" && annotation.FieldName == "outcome" && annotation.TextValue == "The task completed" {
				return
			}
		}
		t.Fatalf("text-valued MetadataUsage was omitted from resolved evidence: %+v", result.Resolved.TextAnnotations)
	})

	t.Run("empty model", func(t *testing.T) {
		scope := contracts.EvidenceScope{ProjectId: "empty-project", SnapshotId: "snapshot-a"}
		root := writeEvidenceFixture(t, map[string]string{"model/system_model.sysml": ""})
		result := runEvidenceCall(t, root, scope, contracts.ModelEvidenceCall{
			Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
		})
		if result.Blocker != nil || result.Resolved == nil || len(result.Resolved.RootNamespaces) != 0 {
			t.Fatalf("valid empty model did not return empty typed evidence: %+v", result)
		}
	})
}

func writeEvidenceFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, contents := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func runEvidenceCall(t *testing.T, root string, scope contracts.EvidenceScope, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	sysml, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatalf("find pinned OpenSysML CLI: %v", err)
	}
	requests := make(chan contracts.ModelEvidenceCall)
	results := make(chan contracts.ModelEvidenceResult)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	done := make(chan error, 1)
	go func() {
		done <- (modeladapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root}).Run(ctx, contracts.ModelEvidencePort{Request: requests, Result: results})
	}()
	result := exchange(t, ctx, requests, results, call)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("model adapter did not stop after cancellation")
	}
	return result
}
