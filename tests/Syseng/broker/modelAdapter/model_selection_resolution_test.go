package modeladapter_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestResolveSelectionBindsAuthenticatedCallerToConfiguredSnapshot(t *testing.T) {
	root := modelSelectionSnapshot(t)
	scope := contracts.EvidenceScope{ProjectId: "project-17", SnapshotId: "snapshot-42"}
	adapter := modeladapter.Adapter{Scope: scope, SnapshotRoot: root}

	for _, role := range []identity.CallerRole{identity.CallerRoleAgent, identity.CallerRoleEngineer} {
		t.Run(string(role), func(t *testing.T) {
			call := modelSelectionCall(scope, role)
			result := resolveModelSelection(t, adapter, call)
			if result.Exchange != call.Exchange || result.Blocker != nil || result.Bound == nil {
				t.Fatalf("configured model selection was not resolved: %+v", result)
			}
			if result.Bound.Scope != scope || result.Bound.ModelEntry != "model/system_model.sysml" {
				t.Fatalf("resolved selection was not bound to canonical snapshot data: %+v", result.Bound)
			}
		})
	}
}

func TestResolveSelectionUsesStoredEntrySpelling(t *testing.T) {
	root := modelSelectionSnapshot(t)
	scope := contracts.EvidenceScope{ProjectId: "project-17", SnapshotId: "snapshot-42"}
	call := modelSelectionCall(scope, identity.CallerRoleEngineer)
	const storedEntry = "model/system_model.sysml"
	call.ModelEntry = "MODEL/SYSTEM_MODEL.SYSML"
	alias, err := os.Stat(filepath.Join(root, filepath.FromSlash(call.ModelEntry)))
	if os.IsNotExist(err) {
		t.Skip("the fixture filesystem distinguishes case variants")
	}
	if err != nil {
		t.Fatal(err)
	}
	stored, err := os.Stat(filepath.Join(root, filepath.FromSlash(storedEntry)))
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(alias, stored) {
		t.Fatal("the case variant does not identify the fixture entry")
	}
	result := resolveModelSelection(t, modeladapter.Adapter{Scope: scope, SnapshotRoot: root}, call)
	if result.Exchange != call.Exchange || result.Blocker != nil || result.Bound == nil {
		t.Fatalf("case variant selection did not bind: %#v", result)
	}
	if result.Bound.ModelEntry != storedEntry {
		t.Fatalf("case variant bound entry = %q, want %q", result.Bound.ModelEntry, storedEntry)
	}
}

func TestResolveSelectionRejectsEntriesOutsideTheLegacySourceRoot(t *testing.T) {
	root := modelSelectionSnapshot(t)
	scope := contracts.EvidenceScope{ProjectId: "project-17", SnapshotId: "snapshot-42"}
	call := modelSelectionCall(scope, identity.CallerRoleEngineer)
	call.ModelEntry = "root.sysml"
	if err := os.WriteFile(filepath.Join(root, call.ModelEntry), []byte("package RootFile;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := resolveModelSelection(t, modeladapter.Adapter{Scope: scope, SnapshotRoot: root}, call)
	assertSelectionBlocked(t, result, call.Exchange)
}

func TestResolveSelectionRejectsUnverifiedInputs(t *testing.T) {
	root := modelSelectionSnapshot(t)
	scope := contracts.EvidenceScope{ProjectId: "project-17", SnapshotId: "snapshot-42"}
	outside := filepath.Join(t.TempDir(), "escape.sysml")
	if err := os.WriteFile(outside, []byte("package Outside;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	symlink := filepath.Join(root, "model", "escape.sysml")
	if err := os.Symlink(outside, symlink); err != nil {
		t.Fatalf("create snapshot escape fixture: %v", err)
	}

	cases := []struct {
		name string
		edit func(*contracts.ModelSelectionResolutionCall)
	}{
		{name: "wrong project", edit: func(call *contracts.ModelSelectionResolutionCall) { call.Caller.ProjectId = "project-18" }},
		{name: "wrong snapshot", edit: func(call *contracts.ModelSelectionResolutionCall) { call.SnapshotKey = "snapshot-43" }},
		{name: "missing snapshot key", edit: func(call *contracts.ModelSelectionResolutionCall) { call.SnapshotKey = "" }},
		{name: "missing invocation id", edit: func(call *contracts.ModelSelectionResolutionCall) { call.Exchange.InvocationId = "" }},
		{name: "missing request id", edit: func(call *contracts.ModelSelectionResolutionCall) { call.Exchange.RequestId = "" }},
		{name: "missing principal", edit: func(call *contracts.ModelSelectionResolutionCall) { call.Caller.PrincipalId = "" }},
		{name: "empty model entry", edit: func(call *contracts.ModelSelectionResolutionCall) { call.ModelEntry = "" }},
		{name: "unknown role", edit: func(call *contracts.ModelSelectionResolutionCall) { call.Caller.Role = identity.CallerRole("admin") }},
		{name: "path traversal", edit: func(call *contracts.ModelSelectionResolutionCall) { call.ModelEntry = "../outside.sysml" }},
		{name: "missing entry", edit: func(call *contracts.ModelSelectionResolutionCall) { call.ModelEntry = "model/missing.sysml" }},
		{name: "symlink escape", edit: func(call *contracts.ModelSelectionResolutionCall) { call.ModelEntry = "model/escape.sysml" }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			call := modelSelectionCall(scope, identity.CallerRoleAgent)
			test.edit(&call)
			result := resolveModelSelection(t, modeladapter.Adapter{Scope: scope, SnapshotRoot: root}, call)
			assertSelectionBlocked(t, result, call.Exchange)
		})
	}
}

func TestResolveSelectionRejectsIncompleteConfiguredScope(t *testing.T) {
	root := modelSelectionSnapshot(t)
	scope := contracts.EvidenceScope{ProjectId: "project-17", SnapshotId: "snapshot-42"}
	for name, configuredScope := range map[string]contracts.EvidenceScope{
		"missing project":  {SnapshotId: scope.SnapshotId},
		"missing snapshot": {ProjectId: scope.ProjectId},
	} {
		t.Run(name, func(t *testing.T) {
			call := modelSelectionCall(scope, identity.CallerRoleEngineer)
			adapter := modeladapter.Adapter{Scope: configuredScope, SnapshotRoot: root}
			assertSelectionBlocked(t, resolveModelSelection(t, adapter, call), call.Exchange)
		})
	}
	t.Run("unavailable snapshot root", func(t *testing.T) {
		call := modelSelectionCall(scope, identity.CallerRoleEngineer)
		adapter := modeladapter.Adapter{Scope: scope, SnapshotRoot: filepath.Join(t.TempDir(), "missing")}
		assertSelectionBlocked(t, resolveModelSelection(t, adapter, call), call.Exchange)
	})
}

func TestResolveSelectionStopsWhenInputChannelCloses(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	requests := make(chan *contracts.ModelSelectionResolutionCall)
	close(requests)
	done := make(chan error, 1)
	go func() {
		done <- (modeladapter.Adapter{}).Run(ctx, contracts.ModelEvidencePort{
			ResolveSelection: requests, ResolvedSelection: make(chan *contracts.ModelSelectionResolutionResult),
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("closed selection input returned an error: %v", err)
		}
	case <-ctx.Done():
		t.Fatalf("model adapter did not stop after selection input closed: %v", ctx.Err())
	}
}

func TestResolveSelectionCanBeCanceledWhileResponseIsBlocked(t *testing.T) {
	root := modelSelectionSnapshot(t)
	scope := contracts.EvidenceScope{ProjectId: "project-17", SnapshotId: "snapshot-42"}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	requests := make(chan *contracts.ModelSelectionResolutionCall)
	results := make(chan *contracts.ModelSelectionResolutionResult)
	done := make(chan error, 1)
	go func() {
		done <- (modeladapter.Adapter{Scope: scope, SnapshotRoot: root}).Run(ctx, contracts.ModelEvidencePort{
			ResolveSelection: requests, ResolvedSelection: results,
		})
	}()
	call := modelSelectionCall(scope, identity.CallerRoleAgent)
	sent := make(chan struct{})
	go func() {
		select {
		case requests <- &call:
			close(sent)
		case <-ctx.Done():
		}
	}()
	select {
	case <-sent:
		cancel()
	case <-ctx.Done():
		t.Fatalf("model adapter did not receive selection call: %v", ctx.Err())
	}
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("model adapter returned %v after cancellation, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("model adapter did not stop while its response channel was blocked")
	}
}

func modelSelectionSnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "model", "system_model.sysml")
	if err := os.MkdirAll(filepath.Dir(entry), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte("package SelectionFixture;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func modelSelectionCall(scope contracts.EvidenceScope, role identity.CallerRole) contracts.ModelSelectionResolutionCall {
	return contracts.ModelSelectionResolutionCall{
		Exchange:    contracts.EvidenceExchange{InvocationId: "invocation-9", RequestId: "request-31"},
		Caller:      identity.AuthenticatedCaller{PrincipalId: "principal-5", ProjectId: scope.ProjectId, Role: role},
		SnapshotKey: scope.SnapshotId,
		ModelEntry:  "model/./system_model.sysml",
	}
}

func resolveModelSelection(t *testing.T, adapter modeladapter.Adapter, call contracts.ModelSelectionResolutionCall) contracts.ModelSelectionResolutionResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	requests := make(chan *contracts.ModelSelectionResolutionCall)
	results := make(chan *contracts.ModelSelectionResolutionResult)
	done := make(chan error, 1)
	go func() {
		done <- adapter.Run(ctx, contracts.ModelEvidencePort{ResolveSelection: requests, ResolvedSelection: results})
	}()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("model adapter did not stop after cancellation")
		}
	}()
	select {
	case requests <- &call:
	case <-ctx.Done():
		t.Fatalf("send model selection resolution call: %v", ctx.Err())
	}
	select {
	case result := <-results:
		if result == nil {
			t.Fatal("model adapter returned a nil model selection result")
		}
		return *result
	case <-ctx.Done():
		t.Fatalf("receive model selection resolution result: %v", ctx.Err())
	}
	return contracts.ModelSelectionResolutionResult{}
}

func assertSelectionBlocked(t *testing.T, result contracts.ModelSelectionResolutionResult, exchange contracts.EvidenceExchange) {
	t.Helper()
	if result.Exchange != exchange || result.Blocker == nil || *result.Blocker == "" || result.Bound != nil {
		t.Fatalf("invalid model selection was not returned as a scoped blocker: %+v", result)
	}
}
