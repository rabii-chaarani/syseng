//go:build darwin && arm64

package repositoryAdapter_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const pinnedGitExecutable = "/opt/homebrew/bin/git"

func TestImmutableGitReaderUsesRegisteredProjectAndCommit(t *testing.T) {
	if _, err := os.Stat(pinnedGitExecutable); err != nil {
		t.Fatalf("pinned Git executable: %v", err)
	}
	fixture := newImmutableGitFixture(t)
	registrations := []repositoryAdapter.GitSnapshotRegistration{{
		ProjectID: "project-a", SelectionKey: "release:stable", GitDir: fixture.gitDir, CommitID: fixture.commitA,
	}}
	reader, err := repositoryAdapter.NewImmutableGitReader(pinnedGitExecutable, registrations)
	if err != nil {
		t.Fatalf("create immutable Git reader: %v", err)
	}

	call := &contracts.RepositorySelectionResolutionCall{
		Exchange: contracts.EvidenceExchange{InvocationId: "invocation-native-git", RequestId: "request-native-git"},
		Caller: sysengcontracts.AuthenticatedCaller{
			PrincipalId: "agent-1", ProjectId: "project-a", Role: sysengcontracts.CallerRoleAgent,
		},
		SnapshotKey: "release:stable",
	}
	selected := roundTripSelection(t, call, func(ctx context.Context, port contracts.RepositoryEvidencePort) {
		repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, reader.ResolveSelection)
	})
	if selected == nil || selected.Blocker != nil || selected.Scope == nil || selected.Exchange != call.Exchange {
		t.Fatalf("typed selection result = %#v, want the registered immutable scope and exact exchange", selected)
	}
	scope := *selected.Scope
	if scope != (contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: fixture.commitA}) {
		t.Fatalf("resolved scope = %#v, want project-a at direct commit %s", scope, fixture.commitA)
	}

	if head := gitText(t, pinnedGitExecutable, fixture.workTree, "rev-parse", "refs/heads/main"); head != fixture.commitA {
		t.Fatalf("registration baseline main = %s, want commit A %s", head, fixture.commitA)
	}
	moveMainBranchAndAddReplacement(t, fixture)
	if head := gitText(t, pinnedGitExecutable, fixture.workTree, "rev-parse", "refs/heads/main"); head != fixture.commitB {
		t.Fatalf("after resolution main = %s, want commit B %s", head, fixture.commitB)
	}
	if working, err := os.ReadFile(filepath.Join(fixture.workTree, "src", "Go.mod")); err != nil || string(working) != "module example.invalid/commit-b\n" {
		t.Fatalf("after resolution working manifest = %q, %v", working, err)
	}
	attacker := newImmutableGitRepo(t, "attacker")
	writeImmutableGitFile(t, attacker.workTree, "src/Go.mod", []byte("module attacker.invalid/repository\n"))
	gitAt(t, pinnedGitExecutable, attacker.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, attacker.workTree, "commit", "-q", "-m", "attacker")
	t.Setenv("GIT_DIR", filepath.Join(attacker.workTree, ".git"))
	t.Setenv("GIT_WORK_TREE", attacker.workTree)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(attacker.workTree, ".git", "index"))
	t.Setenv("GIT_OBJECT_DIRECTORY", filepath.Join(attacker.workTree, ".git", "objects"))
	t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", filepath.Join(attacker.workTree, ".git", "objects"))
	t.Setenv("GIT_NAMESPACE", "untrusted")
	t.Setenv("GIT_NO_LAZY_FETCH", "")

	if got := gitAt(t, pinnedGitExecutable, fixture.workTree, "--git-dir", fixture.gitDir, "cat-file", "blob", fixture.commitA+":src/Go.mod"); !bytes.Equal(got, fixture.decoyBytes) {
		t.Fatalf("replacement control bytes = %q, want decoy %q", got, fixture.decoyBytes)
	}
	if got := gitAt(t, pinnedGitExecutable, fixture.workTree, "--no-replace-objects", "--git-dir", fixture.gitDir, "cat-file", "blob", fixture.commitA+":src/Go.mod"); !bytes.Equal(got, fixture.originalBytes) {
		t.Fatalf("no-replace control bytes = %q, want original %q", got, fixture.originalBytes)
	}

	before := immutableGitTreeState(t, fixture.workTree)
	got, err := reader.ReadFile(context.Background(), scope, "src/Go.mod")
	if err != nil || !bytes.Equal(got, fixture.originalBytes) {
		t.Fatalf("read admitted commit after branch move/replacement/ambient Git overrides: bytes=%q err=%v", got, err)
	}
	assertGitNotFound(t, reader, scope, "src/go.mod")
	assertGitNotFound(t, reader, scope, "src/missing.txt")

	invalidPath := assertGitReadFailure(t, reader, scope, "../outside")
	magicPath := assertGitReadFailure(t, reader, scope, ":(glob)src/*")
	absolutePath := assertGitReadFailure(t, reader, scope, filepath.Join(fixture.workTree, "src", "Go.mod"))
	symlink := assertGitReadFailure(t, reader, scope, "src/link")
	submodule := assertGitReadFailure(t, reader, scope, "modules/child")
	tree := assertGitReadFailure(t, reader, scope, "src")
	assertDistinctGitErrors(t, map[string]error{
		"invalid path": invalidPath, "pathspec magic": magicPath, "absolute path": absolutePath,
		"symlink": symlink, "submodule": submodule, "tree": tree,
	})

	foreignCall := *call
	foreignCall.Caller.ProjectId = "project-b"
	if _, err := reader.ResolveSelection(context.Background(), foreignCall); err == nil {
		t.Fatal("selection resolved for a project without a registration")
	}
	invalidRole := *call
	invalidRole.Caller.Role = ""
	if _, err := reader.ResolveSelection(context.Background(), invalidRole); err == nil {
		t.Fatal("selection resolved for an invalid caller role")
	}
	foreignScope := contracts.EvidenceScope{ProjectId: "project-b", SnapshotId: fixture.commitA}
	assertGitReadFailure(t, reader, foreignScope, "src/Go.mod")
	unboundScope := contracts.EvidenceScope{ProjectId: "project-a", SnapshotId: fixture.commitB}
	assertGitReadFailure(t, reader, unboundScope, "src/Go.mod")

	assertImmutableGitRegistrationRejected(t, fixture, "not-a-full-object-id")
	assertImmutableGitRegistrationRejected(t, fixture, fixture.commitA[:12])
	assertImmutableGitRegistrationRejected(t, fixture, "main")
	assertImmutableGitRegistrationRejected(t, fixture, fixture.tagObject)
	if got := gitText(t, pinnedGitExecutable, fixture.workTree, "rev-parse", "refs/heads/main"); got != fixture.commitB {
		t.Fatalf("main branch = %s, want moved commit %s", got, fixture.commitB)
	}
	if after := immutableGitTreeState(t, fixture.workTree); !reflect.DeepEqual(before, after) {
		t.Fatal("reader changed the registered repository, refs, objects, config, index, or worktree")
	}
}

type immutableGitFixture struct {
	workTree, gitDir, childRepo string
	commitA, commitB, tagObject string
	originalBytes, decoyBytes   []byte
}

type immutableGitRepo struct{ workTree string }

func newImmutableGitRepo(t *testing.T, name string) immutableGitRepo {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	gitAt(t, pinnedGitExecutable, root, "init", "-q", "--initial-branch=main")
	gitAt(t, pinnedGitExecutable, root, "config", "user.name", "Syseng Git snapshot test")
	gitAt(t, pinnedGitExecutable, root, "config", "user.email", "git-snapshot@example.invalid")
	return immutableGitRepo{workTree: root}
}

func newImmutableGitFixture(t *testing.T) immutableGitFixture {
	t.Helper()
	child := newImmutableGitRepo(t, "child")
	writeImmutableGitFile(t, child.workTree, "child.txt", []byte("child commit\n"))
	gitAt(t, pinnedGitExecutable, child.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, child.workTree, "commit", "-q", "-m", "child")
	childCommit := gitText(t, pinnedGitExecutable, child.workTree, "rev-parse", "HEAD")

	registered := newImmutableGitRepo(t, "registered")
	original := []byte("module example.invalid/commit-a\n\x00binary tail\n")
	writeImmutableGitFile(t, registered.workTree, "src/Go.mod", original)
	if err := os.Symlink("Go.mod", filepath.Join(registered.workTree, "src", "link")); err != nil {
		t.Fatal(err)
	}
	gitAt(t, pinnedGitExecutable, registered.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, registered.workTree, "update-index", "--add", "--cacheinfo", "160000,"+childCommit+",modules/child")
	gitAt(t, pinnedGitExecutable, registered.workTree, "commit", "-q", "-m", "commit A")
	commitA := gitText(t, pinnedGitExecutable, registered.workTree, "rev-parse", "HEAD")
	if len(commitA) != 40 || gitText(t, pinnedGitExecutable, registered.workTree, "cat-file", "-t", commitA) != "commit" {
		t.Fatalf("registered object %q is not a full direct Git commit", commitA)
	}
	gitAt(t, pinnedGitExecutable, registered.workTree, "tag", "-a", "release-v1", "-m", "annotated tag", commitA)
	tagObject := gitText(t, pinnedGitExecutable, registered.workTree, "rev-parse", "refs/tags/release-v1")
	if gitText(t, pinnedGitExecutable, registered.workTree, "cat-file", "-t", tagObject) != "tag" {
		t.Fatalf("annotated tag object %q was unexpectedly peeled", tagObject)
	}

	later := []byte("module example.invalid/commit-b\n")
	writeImmutableGitFile(t, registered.workTree, "src/Go.mod", later)
	gitAt(t, pinnedGitExecutable, registered.workTree, "add", "src/Go.mod")
	gitAt(t, pinnedGitExecutable, registered.workTree, "commit", "-q", "-m", "commit B")
	commitB := gitText(t, pinnedGitExecutable, registered.workTree, "rev-parse", "refs/heads/main")
	gitAt(t, pinnedGitExecutable, registered.workTree, "reset", "--hard", commitA)
	return immutableGitFixture{
		workTree: registered.workTree, gitDir: filepath.Join(registered.workTree, ".git"), childRepo: child.workTree,
		commitA: commitA, commitB: commitB, tagObject: tagObject, originalBytes: original,
		decoyBytes: []byte("module example.invalid/replacement-decoy\n"),
	}
}

func moveMainBranchAndAddReplacement(t *testing.T, fixture immutableGitFixture) {
	t.Helper()
	repo := newImmutableGitRepo(t, "decoy-repository")
	writeImmutableGitFile(t, repo.workTree, "src/Go.mod", fixture.decoyBytes)
	gitAt(t, pinnedGitExecutable, repo.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, repo.workTree, "commit", "-q", "-m", "replacement decoy")
	decoyCommit := gitText(t, pinnedGitExecutable, repo.workTree, "rev-parse", "HEAD")
	gitAt(t, pinnedGitExecutable, fixture.workTree, "switch", "--orphan", "decoy")
	gitAt(t, pinnedGitExecutable, fixture.workTree, "rm", "-q", "-rf", "--cached", "--ignore-unmatch", ".")
	if err := os.RemoveAll(filepath.Join(fixture.workTree, "src")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(fixture.workTree, "modules")); err != nil {
		t.Fatal(err)
	}
	writeImmutableGitFile(t, fixture.workTree, "src/Go.mod", fixture.decoyBytes)
	gitAt(t, pinnedGitExecutable, fixture.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, fixture.workTree, "commit", "-q", "-m", "replacement commit")
	decoyCommit = gitText(t, pinnedGitExecutable, fixture.workTree, "rev-parse", "HEAD")
	gitAt(t, pinnedGitExecutable, fixture.workTree, "switch", "main")
	gitAt(t, pinnedGitExecutable, fixture.workTree, "reset", "--hard", fixture.commitB)
	gitAt(t, pinnedGitExecutable, fixture.workTree, "replace", fixture.commitA, decoyCommit)
}

func assertImmutableGitRegistrationRejected(t *testing.T, fixture immutableGitFixture, commitID string) {
	t.Helper()
	_, err := repositoryAdapter.NewImmutableGitReader(pinnedGitExecutable, []repositoryAdapter.GitSnapshotRegistration{{
		ProjectID: "project-a", SelectionKey: "release:stable", GitDir: fixture.gitDir, CommitID: commitID,
	}})
	if err == nil {
		t.Fatalf("registration accepted non-direct or non-full object %q", commitID)
	}
}

func assertGitNotFound(t *testing.T, reader *repositoryAdapter.ImmutableGitReader, scope contracts.EvidenceScope, path string) {
	t.Helper()
	contents, err := reader.ReadFile(context.Background(), scope, path)
	if err == nil || !errors.Is(err, fs.ErrNotExist) || len(contents) != 0 {
		t.Fatalf("ReadFile(%q) = %q, %v; want empty result wrapping fs.ErrNotExist", path, contents, err)
	}
}

func assertGitReadFailure(t *testing.T, reader *repositoryAdapter.ImmutableGitReader, scope contracts.EvidenceScope, path string) error {
	t.Helper()
	contents, err := reader.ReadFile(context.Background(), scope, path)
	if err == nil || errors.Is(err, fs.ErrNotExist) || len(contents) != 0 {
		t.Fatalf("ReadFile(%q) = %q, %v; want a distinct refusal with no content", path, contents, err)
	}
	return err
}

func assertDistinctGitErrors(t *testing.T, failures map[string]error) {
	t.Helper()
	seen := map[string]string{}
	for name, err := range failures {
		text := err.Error()
		if previous, ok := seen[text]; ok {
			t.Fatalf("%s and %s returned indistinguishable errors: %q", previous, name, text)
		}
		seen[text] = name
	}
}

func writeImmutableGitFile(t *testing.T, root, relative string, contents []byte) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
}

func gitAt(t *testing.T, executable, directory string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(executable, args...)
	cmd.Dir = directory
	cmd.Env = immutableGitTestEnvironment()
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return output
}

func gitText(t *testing.T, executable, directory string, args ...string) string {
	t.Helper()
	return strings.TrimSpace(string(gitAt(t, executable, directory, args...)))
}

func immutableGitTestEnvironment() []string {
	return []string{
		"PATH=/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin",
		"LC_ALL=C", "TZ=UTC", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_TERMINAL_PROMPT=0", "GIT_AUTHOR_NAME=Syseng Git snapshot test",
		"GIT_AUTHOR_EMAIL=git-snapshot@example.invalid", "GIT_COMMITTER_NAME=Syseng Git snapshot test",
		"GIT_COMMITTER_EMAIL=git-snapshot@example.invalid", "GIT_AUTHOR_DATE=2001-01-01T00:00:00Z",
		"GIT_COMMITTER_DATE=2001-01-01T00:00:00Z",
	}
}

func immutableGitTreeState(t *testing.T, root string) map[string]string {
	t.Helper()
	state := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			state[relative] = "symlink:" + link
			return nil
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		hash := sha256.Sum256(contents)
		state[relative] = fmt.Sprintf("%s:%s:%04o", relative, hex.EncodeToString(hash[:]), info.Mode().Perm())
		return nil
	})
	if err != nil {
		t.Fatalf("capture Git fixture state: %v", err)
	}
	return state
}
