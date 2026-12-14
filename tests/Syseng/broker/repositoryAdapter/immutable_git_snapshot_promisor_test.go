//go:build darwin && arm64

package repositoryAdapter_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestImmutableGitReaderDoesNotLazyFetchPromisedBlob(t *testing.T) {
	root := t.TempDir()
	source := newImmutableGitRepo(t, "promisor-source")
	blob := []byte("module example.invalid/promised\n")
	writeImmutableGitFile(t, source.workTree, "Go.mod", blob)
	gitAt(t, pinnedGitExecutable, source.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, source.workTree, "commit", "-q", "-m", "promised blob")
	commitID := gitText(t, pinnedGitExecutable, source.workTree, "rev-parse", "HEAD")
	blobID := gitText(t, pinnedGitExecutable, source.workTree, "rev-parse", "HEAD:Go.mod")

	remote := filepath.Join(root, "remote.git")
	partial := filepath.Join(root, "partial")
	gitAt(t, pinnedGitExecutable, root, "clone", "-q", "--bare", source.workTree, remote)
	gitAt(t, pinnedGitExecutable, remote, "config", "uploadpack.allowFilter", "true")
	gitAt(t, pinnedGitExecutable, root, "-c", "protocol.file.allow=always", "clone", "-q", "--filter=blob:none", "--no-checkout", "file://"+remote, partial)
	gitDir := filepath.Join(partial, ".git")
	if got := gitText(t, pinnedGitExecutable, partial, "rev-parse", "HEAD"); got != commitID {
		t.Fatalf("partial clone commit = %s, want %s", got, commitID)
	}
	assertPromisorBlobMissing(t, gitDir, blobID)

	marker := filepath.Join(root, "promisor-helper-ran")
	helper := filepath.Join(root, "local-promisor-helper")
	helperScript := []byte("#!/bin/sh\nprintf invoked > \"$UC05_PROMISOR_MARKER\"\nexit 1\n")
	if err := os.WriteFile(helper, helperScript, 0o700); err != nil {
		t.Fatal(err)
	}
	gitAt(t, pinnedGitExecutable, partial, "config", "protocol.ext.allow", "always")
	gitAt(t, pinnedGitExecutable, partial, "config", "remote.origin.url", "ext::"+helper)
	gitAt(t, pinnedGitExecutable, partial, "config", "remote.origin.promisor", "true")
	gitAt(t, pinnedGitExecutable, partial, "config", "extensions.partialClone", "origin")

	// Prove the disposable remote helper is reachable when lazy fetch is allowed.
	controlEnv := append(immutableGitTestEnvironment(), "GIT_ALLOW_PROTOCOL=ext", "UC05_PROMISOR_MARKER="+marker)
	if _, err := runImmutableGitProcess(pinnedGitExecutable, partial, controlEnv,
		"--git-dir", gitDir, "cat-file", "blob", blobID); err == nil {
		t.Fatal("unguarded promisor control unexpectedly read a missing blob")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("unguarded control did not invoke its local helper: %v", err)
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	assertPromisorBlobMissing(t, gitDir, blobID)

	reader, err := repositoryAdapter.NewImmutableGitReader(pinnedGitExecutable, []repositoryAdapter.GitSnapshotRegistration{{
		ProjectID: "project-promisor", SelectionKey: "release:partial", GitDir: gitDir, CommitID: commitID,
	}})
	if err != nil {
		t.Fatalf("register partial snapshot: %v", err)
	}
	call := contracts.RepositorySelectionResolutionCall{
		Exchange: contracts.EvidenceExchange{InvocationId: "invocation-promisor", RequestId: "request-promisor"},
		Caller: sysengcontracts.AuthenticatedCaller{
			PrincipalId: "agent-promisor", ProjectId: "project-promisor", Role: sysengcontracts.CallerRoleAgent,
		},
		SnapshotKey: "release:partial",
	}
	scope, err := reader.ResolveSelection(context.Background(), call)
	if err != nil {
		t.Fatalf("resolve partial commit: %v", err)
	}

	before := immutableGitTreeState(t, partial)
	contents, readErr := reader.ReadFile(context.Background(), scope, "Go.mod")
	if readErr == nil || errors.Is(readErr, fs.ErrNotExist) || len(contents) != 0 {
		t.Fatalf("missing promised object result = %q, %v; want a distinct read fault", contents, readErr)
	}
	if _, err := os.Stat(marker); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("reader attempted the local promisor helper: %v", err)
	}
	assertPromisorBlobMissing(t, gitDir, blobID)
	if after := immutableGitTreeState(t, partial); !mapsEqual(before, after) {
		t.Fatal("failed read changed the promisor repository or object store")
	}
}

func assertPromisorBlobMissing(t *testing.T, gitDir, blobID string) {
	t.Helper()
	_, err := runImmutableGitProcess(pinnedGitExecutable, gitDir, append(immutableGitTestEnvironment(),
		"GIT_ALLOW_PROTOCOL=", "GIT_NO_LAZY_FETCH=1"), "--no-replace-objects", "--no-lazy-fetch",
		"--git-dir", gitDir, "cat-file", "-e", blobID)
	if err == nil {
		t.Fatalf("promisor blob %s unexpectedly exists locally", blobID)
	}
}

func runImmutableGitProcess(executable, directory string, environment []string, args ...string) ([]byte, error) {
	command := exec.Command(executable, args...)
	command.Dir = directory
	command.Env = environment
	return command.CombinedOutput()
}

func mapsEqual(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}
