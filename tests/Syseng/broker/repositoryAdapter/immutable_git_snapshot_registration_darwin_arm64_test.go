//go:build darwin && arm64

package repositoryAdapter_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestImmutableGitReaderRejectsChangedRegistration(t *testing.T) {
	fixture := newImmutableGitFixture(t)
	ctx := t.Context()
	registration := repositoryAdapter.GitSnapshotRegistration{
		ProjectID: "project-a", SelectionKey: "registered", GitDir: fixture.gitDir, CommitID: fixture.commitA,
	}
	reader, err := repositoryAdapter.NewImmutableGitReader(pinnedGitExecutable, []repositoryAdapter.GitSnapshotRegistration{registration})
	if err != nil {
		t.Fatal(err)
	}
	request := contracts.RepositorySelectionResolutionCall{
		Exchange:    contracts.EvidenceExchange{InvocationId: "application", RequestId: "source"},
		Caller:      sysengcontracts.AuthenticatedCaller{PrincipalId: "agent-a", ProjectId: registration.ProjectID, Role: sysengcontracts.CallerRoleAgent},
		SnapshotKey: registration.SelectionKey,
	}
	scope, err := reader.ResolveSelection(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("object alternates added after selection", func(t *testing.T) {
		alternates := filepath.Join(fixture.gitDir, "objects", "info", "alternates")
		if err := os.WriteFile(alternates, []byte(filepath.Join(fixture.childRepo, ".git", "objects")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Remove(alternates); err != nil {
				t.Error(err)
			}
		})
		assertChangedGitRegistrationRefused(t, ctx, reader, request, scope)
	})
	t.Run("repository replaced with one containing the same commit", func(t *testing.T) {
		replacement := cloneRegisteredGitDir(t, fixture)
		if err := os.Rename(fixture.gitDir, filepath.Join(t.TempDir(), "retired.git")); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(replacement, fixture.gitDir); err != nil {
			t.Fatal(err)
		}
		assertChangedGitRegistrationRefused(t, ctx, reader, request, scope)
	})
}

func TestImmutableGitReaderRejectsCaseAliasedCommitAcrossRegistrations(t *testing.T) {
	fixture := newImmutableGitFixture(t)
	replacement := cloneRegisteredGitDir(t, fixture)
	_, err := repositoryAdapter.NewImmutableGitReader(pinnedGitExecutable, []repositoryAdapter.GitSnapshotRegistration{
		{ProjectID: "project-a", SelectionKey: "first", GitDir: fixture.gitDir, CommitID: fixture.commitA},
		{ProjectID: "project-a", SelectionKey: "second", GitDir: replacement, CommitID: strings.ToUpper(fixture.commitA)},
	})
	if err == nil {
		t.Fatal("case-aliased registration accepted one commit scope for two repositories")
	}
}

func cloneRegisteredGitDir(t *testing.T, fixture immutableGitFixture) string {
	t.Helper()
	clone := filepath.Join(t.TempDir(), "clone")
	gitAt(t, pinnedGitExecutable, fixture.workTree, "clone", "--quiet", "--no-hardlinks", fixture.workTree, clone)
	if gitText(t, pinnedGitExecutable, clone, "cat-file", "-t", fixture.commitA) != "commit" {
		t.Fatal("fixture clone does not contain the registered commit")
	}
	return filepath.Join(clone, ".git")
}

func assertChangedGitRegistrationRefused(t *testing.T, ctx context.Context, reader *repositoryAdapter.ImmutableGitReader,
	request contracts.RepositorySelectionResolutionCall, scope contracts.EvidenceScope) {
	t.Helper()
	if contents, err := reader.ReadFile(ctx, scope, "src/Go.mod"); err == nil || len(contents) != 0 {
		t.Errorf("changed repository supplied %q, %v", contents, err)
	}
	if selected, err := reader.ResolveSelection(ctx, request); err == nil || selected != (contracts.EvidenceScope{}) {
		t.Errorf("changed repository was allowed to resolve a scope: %+v, %v", selected, err)
	}
}
