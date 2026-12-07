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

func TestLoadsSelectedSnapshotAndBlocksMismatchedScopeWithoutStaleEvidence(t *testing.T) {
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
	entry := filepath.Join(modelDir, "system_model.sysml")
	const source = "package ModelAdapterFixture { item def Root; }\n"
	if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(entry, 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(modelDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(modelDir, 0o700)
		_ = os.Chmod(entry, 0o600)
	})

	scope := contracts.EvidenceScope{ProjectId: "fixture-project", SnapshotId: "snapshot-a"}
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

	load := exchange(t, ctx, requests, results, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
	})
	if load.Scope != scope || load.Blocker != nil || load.Resolved == nil || len(load.Resolved.RootNamespaces) == 0 {
		t.Fatalf("pinned snapshot load returned no resolved evidence: %+v", load)
	}

	mismatchedScope := contracts.EvidenceScope{ProjectId: scope.ProjectId, SnapshotId: "snapshot-b"}
	blocked := exchange(t, ctx, requests, results, contracts.ModelEvidenceCall{
		Scope: mismatchedScope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad,
	})
	if blocked.Scope != mismatchedScope || blocked.Blocker == nil || *blocked.Blocker == "" {
		t.Fatalf("mismatched snapshot did not return a scoped blocker: %+v", blocked)
	}
	if blocked.Resolved != nil || blocked.DraftFingerprint != nil || blocked.Diagnostics != nil || blocked.Observations != nil {
		t.Fatalf("mismatched snapshot returned stale evidence: %+v", blocked)
	}
	if content, err := os.ReadFile(entry); err != nil || string(content) != source {
		t.Fatalf("read-only fixture changed: content=%q err=%v", content, err)
	}
}

func exchange(t *testing.T, ctx context.Context, requests chan<- contracts.ModelEvidenceCall, results <-chan contracts.ModelEvidenceResult, call contracts.ModelEvidenceCall) contracts.ModelEvidenceResult {
	t.Helper()
	select {
	case requests <- call:
	case <-ctx.Done():
		t.Fatalf("send model evidence call: %v", ctx.Err())
	}
	select {
	case result := <-results:
		return result
	case <-ctx.Done():
		t.Fatalf("receive model evidence result: %v", ctx.Err())
	}
	return contracts.ModelEvidenceResult{}
}
