//go:build darwin && arm64

package modeladapter_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC05SelectionReportsTheConfinedReadFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read the fixture without the required file access")
	}
	root, err := filepath.EvalSymlinks(modelSelectionSnapshot(t))
	if err != nil {
		t.Fatal(err)
	}
	const name = "model/system_model.sysml"
	scope := contracts.EvidenceScope{ProjectId: "selection-read-failure", SnapshotId: "verified-snapshot"}
	adapter := modeladapter.Adapter{Scope: scope, SnapshotRoot: root, SysML: "/opt/homebrew/bin/sysml"}
	call := modelSelectionCall(scope, identity.CallerRoleAgent)
	call.Operation = contracts.ModelEvidenceOperationInspectSourceGeneration
	call.ModelEntry = name

	readable := resolveModelSelection(t, adapter, call)
	want := contracts.BoundModelSelection{Scope: scope, ModelEntry: name}
	if readable.Bound == nil || *readable.Bound != want || readable.Exchange != call.Exchange || readable.ReadFailure != nil || readable.Blocker != nil {
		t.Fatalf("same-entry readable control did not produce the bound selection: %+v", readable)
	}

	entry := filepath.Join(root, filepath.FromSlash(name))
	if err := os.Chmod(entry, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(entry, 0o600) })
	_, witness := os.ReadFile(entry)
	if !errors.Is(witness, fs.ErrPermission) {
		t.Fatalf("native fixture does not actually deny a read: %v", witness)
	}

	call.Exchange.RequestId = "confined-denied-read"
	denied := resolveModelSelection(t, adapter, call)
	if denied.Exchange != call.Exchange || denied.Bound != nil || denied.Blocker != nil ||
		denied.ReadFailure == nil || denied.ReadFailure.Scope != scope || !strings.Contains(denied.ReadFailure.Reason, witness.Error()) {
		t.Fatalf("expected the provider's actual confined read failure for the exact exchange and scope, got %+v", denied)
	}
	t.Log(denied.ReadFailure.Reason)
}
