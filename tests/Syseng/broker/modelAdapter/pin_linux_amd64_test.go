package modeladapter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestPortableOpenSysMLPin(t *testing.T) {
	scope := contracts.EvidenceScope{ProjectId: "project", SnapshotId: "commit"}
	const entry = "model/system_model.sysml"
	root := writeEvidenceFixture(t, map[string]string{entry: "package Portable { item def Marker; }"})
	call := contracts.ModelEvidenceCall{Scope: scope, ModelEntry: entry, Operation: contracts.ModelEvidenceOperationLoad}
	t.Run("verified release", func(t *testing.T) {
		result := runEvidenceCall(t, root, scope, call)
		if result.Blocker != nil {
			t.Fatal(*result.Blocker)
		}
		if result.Resolved == nil || result.Scope != scope {
			t.Fatal("missing scoped model")
		}
	})
	t.Run("different executable", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "sysml"), []byte("not the release binary"), 0700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir)
		result := runEvidenceCall(t, root, scope, call)
		if result.Resolved != nil || result.Blocker == nil || !strings.Contains(*result.Blocker, "does not match the approved") {
			t.Fatalf("expected pin refusal, got %+v", result)
		}
	})
}
