//go:build darwin && arm64

package modeladapter_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC05SelectionReadFailureRequiresVerifiedEntryAndAgent(t *testing.T) {
	root := modelSelectionSnapshot(t)
	entry := filepath.Join(root, "model", "system_model.sysml")
	if err := os.Chmod(entry, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(entry, 0o600) })
	scope := contracts.EvidenceScope{ProjectId: "selection-refusals", SnapshotId: "verified"}
	for _, tc := range []struct {
		name   string
		change func(*contracts.ModelSelectionResolutionCall)
	}{
		{"incomplete exchange", func(call *contracts.ModelSelectionResolutionCall) { call.Exchange.RequestId = "" }},
		{"different project", func(call *contracts.ModelSelectionResolutionCall) { call.Caller.ProjectId = "unverified" }},
		{"different snapshot", func(call *contracts.ModelSelectionResolutionCall) { call.SnapshotKey = "unverified" }},
		{"engineer on agent operation", func(call *contracts.ModelSelectionResolutionCall) { call.Caller.Role = identity.CallerRoleEngineer }},
		{"noncanonical entry", func(call *contracts.ModelSelectionResolutionCall) { call.ModelEntry = "model/./system_model.sysml" }},
		{"unverified absent entry", func(call *contracts.ModelSelectionResolutionCall) { call.ModelEntry = "model/missing.sysml" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call := nativeUC05SelectionRequest(scope)
			tc.change(&call)
			result := resolveModelSelection(t, modeladapter.Adapter{Scope: scope, SnapshotRoot: root}, call)
			assertSelectionBlocked(t, result, call.Exchange)
			if result.ReadFailure != nil {
				t.Fatalf("unverified selection was promoted to a typed read failure: %+v", result)
			}
		})
	}

	legacy := nativeUC05SelectionRequest(scope)
	legacy.Caller.Role = identity.CallerRoleEngineer
	legacy.Operation = contracts.ModelEvidenceOperationInspectDesignReview
	legacy.ModelEntry = "model/./system_model.sysml"
	result := resolveModelSelection(t, modeladapter.Adapter{Scope: scope, SnapshotRoot: root}, legacy)
	if result.Bound == nil || result.Bound.ModelEntry != "model/system_model.sysml" ||
		result.Blocker != nil || result.ReadFailure != nil {
		t.Fatalf("existing design-review selection was changed by the UC05 read check: %+v", result)
	}
}

func TestCanceledUC05SelectionSuppliesNoTypedReadFailure(t *testing.T) {
	root := modelSelectionSnapshot(t)
	unreadable := filepath.Join(root, "model", "system_model.sysml")
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0o600) })
	scope := contracts.EvidenceScope{ProjectId: "selection-canceled", SnapshotId: "verified"}
	call := nativeUC05SelectionRequest(scope)
	requests := make(chan *contracts.ModelSelectionResolutionCall, 1)
	requests <- &call
	results := make(chan *contracts.ModelSelectionResolutionResult, 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	adapter := modeladapter.Adapter{Scope: scope, SnapshotRoot: root}
	_ = adapter.Run(ctx, contracts.ModelEvidencePort{ResolveSelection: requests, ResolvedSelection: results})
	select {
	case result := <-results:
		if result != nil && (result.Bound != nil || result.ReadFailure != nil) {
			t.Fatalf("canceled selection supplied authoritative evidence: %+v", result)
		}
	default:
	}
}

func nativeUC05SelectionRequest(scope contracts.EvidenceScope) contracts.ModelSelectionResolutionCall {
	call := modelSelectionCall(scope, identity.CallerRoleAgent)
	call.Operation = contracts.ModelEvidenceOperationInspectSourceGeneration
	call.ModelEntry = "model/system_model.sysml"
	return call
}

func TestUC05SelectionDoesNotAttributeUnreadableParentToTheEntry(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can list the controlled parent without the required file access")
	}
	root := modelSelectionSnapshot(t)
	parent := filepath.Join(root, "model")
	if err := os.Chmod(parent, 0o111); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })
	if _, err := os.ReadDir(parent); !os.IsPermission(err) {
		t.Fatalf("fixture did not deny listing the parent directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent, "system_model.sysml")); err != nil {
		t.Fatalf("fixture parent was not still searchable: %v", err)
	}
	scope := contracts.EvidenceScope{ProjectId: "selection-parent", SnapshotId: "verified"}
	call := nativeUC05SelectionRequest(scope)
	result := resolveModelSelection(t, modeladapter.Adapter{Scope: scope, SnapshotRoot: root}, call)
	assertSelectionBlocked(t, result, call.Exchange)
	if result.ReadFailure != nil {
		t.Fatalf("unverified parent permission was attributed to the leaf entry: %+v", result)
	}
}
