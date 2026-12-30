//go:build darwin && arm64

package modeladapter_test

import (
	"context"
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

func TestUC05SelectionReadFailureRequiresVerifiedEntryAndAgent(t *testing.T) {
	root, err := filepath.EvalSymlinks(modelSelectionSnapshot(t))
	if err != nil {
		t.Fatal(err)
	}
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

	review := nativeUC05SelectionRequest(scope)
	review.Caller.Role = identity.CallerRoleEngineer
	review.Operation = contracts.ModelEvidenceOperationInspectDesignReview
	review.ModelEntry = "model/system_model.sysml"
	adapter := modeladapter.Adapter{Scope: scope, SnapshotRoot: root}
	checkRefusals := func() {
		t.Helper()
		for _, enabled := range []string{"", "1"} {
			t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", enabled)
			for _, path := range []string{"model/./system_model.sysml", review.ModelEntry} {
				if enabled == "1" && path == review.ModelEntry {
					continue
				}
				call := review
				call.ModelEntry = path
				result := resolveModelSelection(t, adapter, call)
				assertSelectionBlocked(t, result, call.Exchange)
				if result.ReadFailure != nil {
					t.Fatal("refused review selection produced a read observation")
				}
			}
		}
	}
	checkRefusals()
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	t.Run("unreadable review", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can read the permission-denied fixture")
		}
		_, denied := os.ReadFile(entry)
		if !errors.Is(denied, fs.ErrPermission) {
			t.Fatalf("expected an unreadable review entry: %v", denied)
		}
		result := resolveModelSelection(t, adapter, review)
		if result.Exchange != review.Exchange || result.Bound != nil || result.Blocker != nil ||
			result.ReadFailure == nil || result.ReadFailure.Scope != scope ||
			!strings.Contains(result.ReadFailure.Reason, denied.Error()) {
			t.Fatalf("expected the exact confined review read failure: %+v", result)
		}
	})
	if err := os.Chmod(entry, 0o600); err != nil {
		t.Fatal(err)
	}
	result := resolveModelSelection(t, adapter, review)
	if result.Exchange != review.Exchange || result.Bound == nil || result.Bound.Scope != scope ||
		result.Bound.ModelEntry != review.ModelEntry || result.Blocker != nil || result.ReadFailure != nil {
		t.Fatalf("expected a scoped readable review selection: %+v", result)
	}
	checkRefusals()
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
