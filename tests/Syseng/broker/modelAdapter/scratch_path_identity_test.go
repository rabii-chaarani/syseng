package modeladapter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestLoadAndValidateRejectCaseAliasedTempParentsBeforeCreating(t *testing.T) {
	for _, operation := range []contracts.ModelEvidenceOperation{
		contracts.ModelEvidenceOperationLoad,
		contracts.ModelEvidenceOperationValidate,
	} {
		t.Run(string(operation), func(t *testing.T) {
			scope := contracts.EvidenceScope{ProjectId: "case-aliased-temp-parent-project", SnapshotId: "snapshot-a"}
			root := writeEvidenceFixture(t, map[string]string{
				"model/system_model.sysml": "package Snapshot { item def Root; }\n",
			})
			actualParent := filepath.Join(root, "scratch")
			if err := os.Mkdir(actualParent, 0o700); err != nil {
				t.Fatal(err)
			}
			aliasParent := filepath.Join(caseAlias(root), "scratch")
			actualInfo, err := os.Stat(actualParent)
			if err != nil {
				t.Fatal(err)
			}
			aliasInfo, err := os.Stat(aliasParent)
			if os.IsNotExist(err) {
				t.Skip("temporary filesystem is case-sensitive; no directory alias exists")
			}
			if err != nil {
				t.Fatalf("stat case-aliased temp parent: %v", err)
			}
			if !os.SameFile(actualInfo, aliasInfo) {
				t.Skip("case-varied temp parent is a distinct directory on this filesystem")
			}

			resolvedRoot, err := filepath.EvalSymlinks(root)
			if err != nil {
				t.Fatal(err)
			}
			resolvedParent, err := filepath.EvalSymlinks(aliasParent)
			if err != nil {
				t.Fatalf("resolve case-aliased temp parent: %v", err)
			}
			rel, err := filepath.Rel(resolvedRoot, resolvedParent)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && rel != ".." {
				t.Skip("EvalSymlinks canonicalized the case alias inside the snapshot")
			}
			aliasRootInfo, err := os.Stat(filepath.Dir(resolvedParent))
			if err != nil {
				t.Fatalf("stat case-aliased snapshot ancestor: %v", err)
			}
			rootInfo, err := os.Stat(resolvedRoot)
			if err != nil {
				t.Fatal(err)
			}
			if !os.SameFile(rootInfo, aliasRootInfo) {
				t.Skip("case-alias parent is not an ancestor of the selected snapshot")
			}

			t.Setenv("TMPDIR", aliasParent)
			fixed := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
			if err := os.Chtimes(actualParent, fixed, fixed); err != nil {
				t.Fatal(err)
			}
			call := contracts.ModelEvidenceCall{
				Scope: scope, ModelEntry: "model/system_model.sysml", Operation: operation,
			}
			if operation == contracts.ModelEvidenceOperationValidate {
				call.Draft = []contracts.SourceFile{{Path: "model/system_model.sysml", Contents: "package Snapshot { item def Root; }\n"}}
			}
			result := runEvidenceCall(t, root, scope, call)
			want := "temporary directory parent is inside the selected snapshot"
			if operation == contracts.ModelEvidenceOperationLoad {
				want = "OpenSysML model resolution failed: " + want
			}
			if result.Scope != scope || result.Resolved != nil || result.Diagnostics != nil ||
				result.Blocker == nil || *result.Blocker != want {
				t.Fatalf("operation did not reject the case-aliased temp parent: %+v", result)
			}
			info, err := os.Stat(actualParent)
			if err != nil {
				t.Fatal(err)
			}
			if entries, err := os.ReadDir(actualParent); err != nil || len(entries) != 0 {
				t.Fatalf("rejected operation left temp files: %v, %v", entries, err)
			}
			if !info.ModTime().Equal(fixed) {
				t.Fatalf("rejected operation changed the temp parent directory mtime: got %v want %v", info.ModTime(), fixed)
			}
		})
	}
}

func caseAlias(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		switch {
		case path[i] >= 'a' && path[i] <= 'z':
			return path[:i] + string(path[i]-('a'-'A')) + path[i+1:]
		case path[i] >= 'A' && path[i] <= 'Z':
			return path[:i] + string(path[i]+('a'-'A')) + path[i+1:]
		}
	}
	return path
}
