//go:build darwin && arm64

package repositoryAdapter_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const materializationEntry = "model/system_model.sysml"

func TestUC05MaterializeModelInputProductionAcceptance(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	rows := committedModelInput(t, fixture.repository.workTree, filepath.Join(fixture.repository.workTree, ".git"), fixture.commitA)
	parentA, parentB := t.TempDir(), t.TempDir()
	inputA, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parentA)
	if err != nil {
		t.Fatalf("materialize commit A for provider A: %v", err)
	}
	closedA := false
	t.Cleanup(func() {
		if !closedA {
			_ = inputA.Close()
		}
	})
	inputB, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parentB)
	if err != nil {
		t.Fatalf("materialize commit A for provider B: %v", err)
	}
	closedB := false
	t.Cleanup(func() {
		if !closedB {
			_ = inputB.Close()
		}
	})
	if inputA.SnapshotRoot == inputB.SnapshotRoot {
		t.Fatalf("independent materializations share root %q", inputA.SnapshotRoot)
	}
	assertMaterializedModelInput(t, inputA, fixture.scope, parentA, fixture.repository.workTree, rows)
	assertMaterializedModelInput(t, inputB, fixture.scope, parentB, fixture.repository.workTree, rows)

	outputA, outputB := t.TempDir(), t.TempDir()
	resultA, err := runProtectedModelAdapterProbe(t, inputA.SnapshotRoot, fixture.scope, outputA)
	if err != nil {
		t.Fatalf("protected provider A did not load commit A: %v", err)
	}
	t.Logf("provider A native protection observation: %s", resultA)
	if err := inputA.Close(); err != nil {
		t.Fatalf("retire provider A input after its adapter and descendants stopped: %v", err)
	}
	closedA = true
	if _, err := os.Lstat(inputA.SnapshotRoot); !os.IsNotExist(err) {
		t.Fatalf("provider A input remains after close: %v", err)
	}
	if _, err := os.Stat(inputB.SnapshotRoot); err != nil {
		t.Fatalf("closing provider A retired provider B input: %v", err)
	}
	resultB, err := runProtectedModelAdapterProbe(t, inputB.SnapshotRoot, fixture.scope, outputB)
	if err != nil {
		t.Fatalf("protected provider B did not load commit A: %v", err)
	}
	t.Logf("provider B native protection observation: %s", resultB)
	if err := inputB.Close(); err != nil {
		t.Fatalf("retire provider B input after its adapter and descendants stopped: %v", err)
	}
	closedB = true
	if _, err := os.Lstat(inputB.SnapshotRoot); !os.IsNotExist(err) {
		t.Fatalf("provider B input remains after close: %v", err)
	}
	if got := gitText(t, pinnedGitExecutable, fixture.repository.workTree, "rev-parse", "HEAD"); got != fixture.commitB {
		t.Fatalf("registered repository moved away from commit B: got %s, want %s", got, fixture.commitB)
	}
}

func assertMaterializedModelInput(t *testing.T, input *repositoryAdapter.MaterializedModelInput, scope contracts.EvidenceScope, parent, projectRoot string, rows []committedModelFile) {
	t.Helper()
	if input == nil || input.Scope != scope || input.ModelEntry != materializationEntry || !pathWithin(parent, input.SnapshotRoot) {
		t.Fatalf("materialized input scope/entry/root = %+v; want scope %v, entry %s, root under %s", input, scope, materializationEntry, parent)
	}
	if pathWithin(projectRoot, input.SnapshotRoot) || pathWithin(filepath.Join(projectRoot, ".git", "objects"), input.SnapshotRoot) {
		t.Fatalf("materialized root is inside project or Git objects: %s", input.SnapshotRoot)
	}
	rootInfo, err := os.Lstat(input.SnapshotRoot)
	if err != nil {
		t.Fatalf("stat materialized root: %v", err)
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 || rootInfo.Mode().Perm()&0o222 != 0 {
		t.Fatalf("materialized root is not a protected directory: info=%v err=%v", rootInfo, err)
	}
	if len(input.Files) != len(rows) {
		t.Fatalf("materialized manifest has %d entries, want %d: %+v", len(input.Files), len(rows), input.Files)
	}
	wantPaths := make([]string, 0, len(rows))
	for i, row := range rows {
		manifest := input.Files[i]
		if manifest.Path != row.path || manifest.Mode != row.mode || manifest.BlobID != row.blob {
			t.Fatalf("materialized manifest[%d] = %+v, want path=%s mode=%s blob=%s", i, manifest, row.path, row.mode, row.blob)
		}
		path := filepath.Join(input.SnapshotRoot, filepath.FromSlash(row.path))
		contents, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(contents, row.contents) {
			t.Fatalf("materialized bytes for %q = %q, %v; want commit A blob %s", row.path, contents, err, row.blob)
		}
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatalf("stat materialized source %q: %v", row.path, err)
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0o222 != 0 {
			t.Fatalf("materialized source %q is not a protected regular file: info=%v err=%v", row.path, info, err)
		}
		wantPaths = append(wantPaths, row.path)
	}
	var gotPaths []string
	err = filepath.WalkDir(input.SnapshotRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode().Perm()&0o222 != 0 {
			return fmt.Errorf("writable materialized path %q has mode %v", path, info.Mode())
		}
		if entry.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("nonregular materialized path %q has mode %v", path, info.Mode())
		}
		rel, err := filepath.Rel(input.SnapshotRoot, path)
		if err != nil {
			return err
		}
		gotPaths = append(gotPaths, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("enumerate materialized tree: %v", err)
	}
	sort.Strings(wantPaths)
	sort.Strings(gotPaths)
	if !equalStrings(gotPaths, wantPaths) {
		t.Fatalf("materialized tree paths = %v, want complete commit A inventory %v", gotPaths, wantPaths)
	}
}

func TestUC05MaterializeModelInputRejectsUnscopedMissingAndUnsafeRequests(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	for _, scope := range []contracts.EvidenceScope{
		{ProjectId: "other-project", SnapshotId: fixture.commitA},
		{ProjectId: "materialization-control", SnapshotId: fixture.commitB},
	} {
		parent := t.TempDir()
		if input, err := fixture.reader.MaterializeModelInput(context.Background(), scope, materializationEntry, parent); err == nil {
			if input != nil {
				_ = input.Close()
			}
			t.Fatalf("materialized unregistered scope %+v", scope)
		}
		assertEmptyDirectory(t, parent)
	}
	parent := t.TempDir()
	if _, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, "model/Missing.sysml", parent); err == nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing entry error = %v, want the existing fs.ErrNotExist distinction", err)
	}
	assertEmptyDirectory(t, parent)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	parent = t.TempDir()
	if _, err := fixture.reader.MaterializeModelInput(ctx, fixture.scope, materializationEntry, parent); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled materialization error = %v, want context.Canceled", err)
	}
	assertEmptyDirectory(t, parent)
	for _, parent := range []string{fixture.repository.workTree, filepath.Join(fixture.repository.workTree, ".git", "objects")} {
		before := gitText(t, pinnedGitExecutable, fixture.repository.workTree, "status", "--porcelain")
		input, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parent)
		if err == nil {
			if input != nil && !pathWithin(fixture.repository.workTree, input.SnapshotRoot) {
				_ = input.Close()
			}
			t.Fatalf("accepted unsafe scratch parent %q", parent)
		}
		if got := gitText(t, pinnedGitExecutable, fixture.repository.workTree, "status", "--porcelain"); got != before {
			t.Fatalf("unsafe scratch request changed repository state: %q", got)
		}
	}
}

func TestUC05MaterializeModelInputCancellationCleansPartialRoot(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	ready := filepath.Join(t.TempDir(), "blob-read-started")
	gitWrapper := filepath.Join(t.TempDir(), "git-delayed")
	script := fmt.Sprintf("#!/usr/bin/python3\nimport os,sys,time\na=sys.argv[1:]\nif 'cat-file' in a and a[a.index('cat-file')+1:a.index('cat-file')+2]==['blob']:\n open(%q,'wb').close()\n time.sleep(30)\nos.execv(%q,[%q,*a])\n", ready, pinnedGitExecutable, pinnedGitExecutable)
	if err := os.WriteFile(gitWrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(gitWrapper, 0o700); err != nil {
		t.Fatal(err)
	}
	reader, scope := newMaterializationScopeWithGit(t, fixture.repository, "delayed-model", "release:delayed", fixture.commitA, gitWrapper)
	parent := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := reader.MaterializeModelInput(ctx, scope, materializationEntry, parent)
		done <- err
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("materializer did not reach the committed blob read")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("mid-read cancellation error = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("materialization did not stop after cancellation")
	}
	assertEmptyDirectory(t, parent)
}

func TestUC05MaterializeModelInputRejectsSymlinkEntry(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	symlink := filepath.Join(fixture.repository.workTree, "model", "link.sysml")
	if err := os.Symlink("system_model.sysml", symlink); err != nil {
		t.Fatal(err)
	}
	gitAt(t, pinnedGitExecutable, fixture.repository.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, fixture.repository.workTree, "commit", "-q", "-m", "symlink source")
	commit := gitText(t, pinnedGitExecutable, fixture.repository.workTree, "rev-parse", "HEAD")
	reader, scope := newMaterializationScope(t, fixture.repository, "symlink-model", "release:symlink", commit)
	parent := t.TempDir()
	if _, err := reader.MaterializeModelInput(context.Background(), scope, "model/link.sysml", parent); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("symlink entry error = %v, want a distinct nonregular-entry refusal", err)
	}
	assertEmptyDirectory(t, parent)
}

func TestUC05MaterializeModelInputRejectsUnrepresentableSourcePath(t *testing.T) {
	repository := newImmutableGitRepo(t, "unrepresentable-model-input")
	writeImmutableGitFile(t, repository.workTree, materializationEntry, []byte("package Entry { item def Root; }\n"))
	writeImmutableGitFile(t, repository.workTree, "model/bad\\name.sysml", []byte("package Invalid { item def Source; }\n"))
	gitAt(t, pinnedGitExecutable, repository.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, repository.workTree, "commit", "-q", "-m", "unrepresentable model path")
	commit := gitText(t, pinnedGitExecutable, repository.workTree, "rev-parse", "HEAD")
	reader, scope := newMaterializationScope(t, repository, "unrepresentable-model", "release:unrepresentable", commit)
	parent := t.TempDir()
	if _, err := reader.MaterializeModelInput(context.Background(), scope, materializationEntry, parent); err == nil {
		t.Fatal("materialized a source path that cannot be represented portably")
	}
	assertEmptyDirectory(t, parent)
}

func TestUC05MaterializeModelInputRejectsGitlinkInSelectedTree(t *testing.T) {
	repository := newImmutableGitRepo(t, "gitlink-model-input")
	child := newImmutableGitRepo(t, "gitlink-child")
	writeImmutableGitFile(t, child.workTree, "child.txt", []byte("submodule commit\n"))
	gitAt(t, pinnedGitExecutable, child.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, child.workTree, "commit", "-q", "-m", "submodule")
	childCommit := gitText(t, pinnedGitExecutable, child.workTree, "rev-parse", "HEAD")
	writeImmutableGitFile(t, repository.workTree, materializationEntry, []byte("package Entry { item def Root; }\n"))
	gitAt(t, pinnedGitExecutable, repository.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, repository.workTree, "update-index", "--add", "--cacheinfo", "160000,"+childCommit+",model/vendor")
	gitAt(t, pinnedGitExecutable, repository.workTree, "commit", "-q", "-m", "gitlink inside model source tree")
	commit := gitText(t, pinnedGitExecutable, repository.workTree, "rev-parse", "HEAD")
	reader, scope := newMaterializationScope(t, repository, "gitlink-model", "release:gitlink", commit)
	parent := t.TempDir()
	if _, err := reader.MaterializeModelInput(context.Background(), scope, materializationEntry, parent); err == nil {
		t.Fatal("materialized a Gitlink on the selected model traversal")
	}
	assertEmptyDirectory(t, parent)
}

func TestUC05MaterializeModelInputRejectsAliasedAncestorNames(t *testing.T) {
	repository := newImmutableGitRepo(t, "alias-model-input")
	workTree := repository.workTree
	entryBlob := gitInputAt(t, pinnedGitExecutable, workTree, []byte("package Entry { item def Root; }\n"), "hash-object", "-w", "--stdin")
	aBlob := gitInputAt(t, pinnedGitExecutable, workTree, []byte("package First { item def A; }\n"), "hash-object", "-w", "--stdin")
	bBlob := gitInputAt(t, pinnedGitExecutable, workTree, []byte("package Second { item def B; }\n"), "hash-object", "-w", "--stdin")
	aTree := gitInputAt(t, pinnedGitExecutable, workTree, []byte(fmt.Sprintf("100644 blob %s\ta.sysml\n", strings.TrimSpace(string(aBlob)))), "mktree")
	bTree := gitInputAt(t, pinnedGitExecutable, workTree, []byte(fmt.Sprintf("100644 blob %s\tb.sysml\n", strings.TrimSpace(string(bBlob)))), "mktree")
	modelTree := gitInputAt(t, pinnedGitExecutable, workTree, []byte(fmt.Sprintf(
		"100644 blob %s\tsystem_model.sysml\n040000 tree %s\tShapes\n040000 tree %s\tshapes\n",
		strings.TrimSpace(string(entryBlob)), strings.TrimSpace(string(aTree)), strings.TrimSpace(string(bTree)))), "mktree")
	rootTree := gitInputAt(t, pinnedGitExecutable, workTree, []byte(fmt.Sprintf("040000 tree %s\tmodel\n", strings.TrimSpace(string(modelTree)))), "mktree")
	commit := gitText(t, pinnedGitExecutable, workTree, "commit-tree", strings.TrimSpace(string(rootTree)), "-m", "aliased model parents")
	reader, scope := newMaterializationScope(t, repository, "alias-model", "release:alias", commit)
	probe := t.TempDir()
	upper, lower := filepath.Join(probe, "Shapes"), filepath.Join(probe, "shapes")
	if err := os.Mkdir(upper, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(lower, 0o700); err == nil {
		t.Skip("filesystem preserves case-distinct ancestor directories")
	}
	upperInfo, err := os.Stat(upper)
	if err != nil {
		t.Fatal(err)
	}
	lowerInfo, err := os.Stat(lower)
	if err != nil || !os.SameFile(upperInfo, lowerInfo) {
		t.Fatalf("case-aliased ancestor paths do not identify the same directory: upper=%v lower=%v err=%v", upperInfo, lowerInfo, err)
	}
	t.Logf("native ancestor identity: Shapes and shapes resolve to the same directory")
	parent := t.TempDir()
	if _, err := reader.MaterializeModelInput(context.Background(), scope, "model/system_model.sysml", parent); err == nil {
		t.Fatal("materialized distinct Git parent spellings that alias on this filesystem")
	}
	assertEmptyDirectory(t, parent)
}

func TestUC05MaterializeModelInputCleansPartialRootAfterBlobReadFailure(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	rows := committedModelInput(t, fixture.repository.workTree, filepath.Join(fixture.repository.workTree, ".git"), fixture.commitA)
	var entryBlob string
	for _, row := range rows {
		if row.path == materializationEntry {
			entryBlob = row.blob
		}
	}
	if entryBlob == "" {
		t.Fatal("fixture entry blob was not found")
	}
	object := filepath.Join(fixture.repository.workTree, ".git", "objects", entryBlob[:2], entryBlob[2:])
	if err := os.Remove(object); err != nil {
		t.Fatalf("remove fixture entry blob to force a committed read failure: %v", err)
	}
	parent := t.TempDir()
	input, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parent)
	if err == nil {
		if input != nil {
			_ = input.Close()
		}
		t.Fatal("materialized a model after its committed entry blob became unreadable")
	}
	assertEmptyDirectory(t, parent)
}

func TestUC05MaterializeModelInputCloseRefusesReplacedRoot(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	parent := t.TempDir()
	input, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parent)
	if err != nil {
		t.Fatalf("materialize model input: %v", err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			_ = input.Close()
		}
	})
	original := input.SnapshotRoot + ".owned"
	if err := os.Rename(input.SnapshotRoot, original); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(input.SnapshotRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(input.SnapshotRoot, "preserve-me")
	if err := os.WriteFile(sentinel, []byte("replacement"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := input.Close(); err == nil {
		t.Fatal("close accepted a replaced root")
	}
	if got, err := os.ReadFile(sentinel); err != nil || string(got) != "replacement" {
		t.Fatalf("close removed or changed the replacement root: %q %v", got, err)
	}
	closed = true
	makeWritableTree(t, input.SnapshotRoot)
	if err := os.RemoveAll(input.SnapshotRoot); err != nil {
		t.Fatal(err)
	}
	makeWritableTree(t, original)
	if err := os.RemoveAll(original); err != nil {
		t.Fatal(err)
	}
}

func TestUC05MaterializeModelInputSandboxedChild(t *testing.T) {
	if os.Getenv("SYSENG_UC05_MATERIALIZATION_CHILD") != "1" {
		return
	}
	scope := contracts.EvidenceScope{ProjectId: os.Getenv("SYSENG_UC05_PROJECT"), SnapshotId: os.Getenv("SYSENG_UC05_SNAPSHOT")}
	if err := loadMaterializedModel(t, os.Getenv("SYSENG_UC05_ROOT"), scope); err != nil {
		t.Fatal(err)
	}
	if os.TempDir() != os.Getenv("SYSENG_UC05_OUTPUT") {
		t.Fatalf("provider output scratch = %q, want isolated output %q (TMPDIR=%q)", os.TempDir(), os.Getenv("SYSENG_UC05_OUTPUT"), os.Getenv("TMPDIR"))
	}
	if err := os.WriteFile(filepath.Join(os.Getenv("SYSENG_UC05_OUTPUT"), "provider-output-writable"), []byte("separate output scratch"), 0o600); err != nil {
		t.Fatalf("provider output scratch is not writable: %v", err)
	}
}

func runProtectedModelAdapterProbe(t *testing.T, inputRoot string, scope contracts.EvidenceScope, output string) (string, error) {
	t.Helper()
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/python3", filepath.Join(workingDirectory, "uc05_materialization_protection_probe.py"),
		inputRoot, output, os.Args[0], "^TestUC05MaterializeModelInputSandboxedChild$", scope.ProjectId, scope.SnapshotId)
	cmd.Env = append(os.Environ(), "TMPDIR="+output)
	result, err := cmd.CombinedOutput()
	if err != nil {
		return string(result), fmt.Errorf("native protection probe: %w\n%s", err, result)
	}
	return strings.TrimSpace(string(result)), nil
}

func newMaterializationScope(t *testing.T, repository immutableGitRepo, projectID, key, commit string) (*repositoryAdapter.ImmutableGitReader, contracts.EvidenceScope) {
	return newMaterializationScopeWithGit(t, repository, projectID, key, commit, pinnedGitExecutable)
}

func newMaterializationScopeWithGit(t *testing.T, repository immutableGitRepo, projectID, key, commit, gitExecutable string) (*repositoryAdapter.ImmutableGitReader, contracts.EvidenceScope) {
	t.Helper()
	reader, err := repositoryAdapter.NewImmutableGitReader(gitExecutable, []repositoryAdapter.GitSnapshotRegistration{{
		ProjectID: projectID, SelectionKey: key, GitDir: filepath.Join(repository.workTree, ".git"), CommitID: commit,
	}})
	if err != nil {
		t.Fatalf("create immutable reader for %s: %v", projectID, err)
	}
	scope, err := reader.ResolveSelection(context.Background(), contracts.RepositorySelectionResolutionCall{
		Exchange:    contracts.EvidenceExchange{InvocationId: "materialization-test", RequestId: "resolve"},
		Caller:      identity.AuthenticatedCaller{PrincipalId: "materialization-test", ProjectId: projectID, Role: identity.CallerRoleAgent},
		SnapshotKey: key,
	})
	if err != nil {
		t.Fatalf("resolve immutable scope for %s: %v", projectID, err)
	}
	return reader, scope
}

func assertEmptyDirectory(t *testing.T, path string) {
	t.Helper()
	entries, err := os.ReadDir(path)
	if err != nil || len(entries) != 0 {
		t.Fatalf("failed materialization left paths under %s: entries=%v err=%v", path, entries, err)
	}
}

func makeWritableTree(t *testing.T, root string) {
	t.Helper()
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		mode := os.FileMode(0o600)
		if entry.IsDir() {
			mode = 0o700
		}
		if err := os.Chmod(path, mode); err != nil {
			return err
		}
		return nil
	})
}
