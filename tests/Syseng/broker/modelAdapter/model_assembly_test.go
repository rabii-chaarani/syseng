package modeladapter_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
)

func TestLoadAssemblesModelSourcesAndProjectsTypedEvidence(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	sysml, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatalf("find pinned OpenSysML CLI: %v", err)
	}

	snapshotRoot := t.TempDir()
	modelDir := filepath.Join(snapshotRoot, "model")
	if err := os.Mkdir(modelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"system_model.sysml": "package AssemblyEntry {\n doc /* entry annotation */\n item def Root;\n dependency PeerLink from Root to AssemblyPeer::Base;\n}\n",
		"peer.sysml":         "package AssemblyPeer {\n doc /* peer annotation */\n item def Base;\n}\n",
	}
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(modelDir, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(modelDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(modelDir, 0o700)
		for name := range files {
			_ = os.Chmod(filepath.Join(modelDir, name), 0o600)
		}
	})

	scope := contracts.EvidenceScope{ProjectId: "assembly-project", SnapshotId: "snapshot-a"}
	adapter := modeladapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: snapshotRoot}
	requests := make(chan contracts.ModelEvidenceCall)
	results := make(chan contracts.ModelEvidenceResult)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- adapter.Run(ctx, contracts.ModelEvidencePort{Request: requests, Result: results})
	}()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("model adapter did not stop after cancellation")
		}
	}()

	loaded := exchange(t, ctx, requests, results, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
	})
	if loaded.Blocker != nil || loaded.Resolved == nil {
		t.Fatalf("source-tree load failed: %+v", loaded)
	}
	rootIDs := make(map[string]bool, len(loaded.Resolved.RootNamespaces))
	for _, root := range loaded.Resolved.RootNamespaces {
		rootIDs[root.ID] = true
	}
	if !rootIDs["AssemblyPeer_ns"] {
		t.Fatalf("peer source was not assembled into the resolved model: roots=%v", loaded.Resolved.RootNamespaces)
	}
	if len(loaded.Resolved.DependencyCandidates) != 1 || loaded.Resolved.DependencyCandidates[0].ID != "AssemblyEntry__PeerLink" {
		t.Fatalf("typed dependency evidence was not projected: %+v", loaded.Resolved.DependencyCandidates)
	}
	annotations := make(map[string]contracts.ResolvedTextAnnotation, len(loaded.Resolved.TextAnnotations))
	for _, annotation := range loaded.Resolved.TextAnnotations {
		annotations[annotation.TextValue] = annotation
	}
	for text, source := range map[string]string{"entry annotation ": "AssemblyEntry", "peer annotation ": "AssemblyPeer"} {
		annotation, ok := annotations[text]
		if !ok || annotation.SourceElement != source || annotation.MetadataDefinition != "KerML::Documentation" || annotation.FieldName != "body" {
			t.Fatalf("typed text annotation was not projected: text=%q annotation=%+v", text, annotation)
		}
	}

	draft := "package AssemblyPeer { item def Replacement; }\n"
	validated := exchange(t, ctx, requests, results, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationValidate,
		Draft: []contracts.SourceFile{{Path: "model/peer.sysml", Contents: draft}},
	})
	if validated.Blocker != nil || validated.Diagnostics == nil || len(validated.Diagnostics.Entries) == 0 {
		t.Fatalf("peer draft did not replace the original source during validation: %+v", validated)
	}
	for name, contents := range files {
		if got, err := os.ReadFile(filepath.Join(modelDir, name)); err != nil || string(got) != contents {
			t.Fatalf("selected snapshot source changed: file=%s content=%q err=%v", name, got, err)
		}
	}
}
