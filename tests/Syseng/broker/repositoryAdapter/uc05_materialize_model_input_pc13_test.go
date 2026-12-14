//go:build darwin && arm64

package repositoryAdapter_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

const pc13SourceGenerationEntry = "model/client.sysml"

func TestUC05MaterializeModelInputRejectsPhysicalScratchAliases(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	repositoryRoot := fixture.repository.workTree
	repositoryAlias := filepath.Join(filepath.Dir(repositoryRoot), strings.ToUpper(filepath.Base(repositoryRoot)))
	requireSameFilesystemObject(t, repositoryRoot, repositoryAlias)
	t.Run("project ancestor", func(t *testing.T) {
		parent := filepath.Join(repositoryAlias, "scratch-parent")
		if err := os.Mkdir(parent, 0o700); err != nil {
			t.Fatal(err)
		}
		expectScratchParentRejected(t, fixture, parent)
	})

	gitDir := filepath.Join(repositoryRoot, ".git")
	gitDirAlias := filepath.Join(repositoryAlias, strings.ToUpper(filepath.Base(gitDir)))
	requireSameFilesystemObject(t, gitDir, gitDirAlias)
	objects := filepath.Join(gitDir, "objects")
	objectsAlias := filepath.Join(gitDirAlias, strings.ToUpper("objects"))
	requireSameFilesystemObject(t, objects, objectsAlias)
	t.Run("Git objects ancestor", func(t *testing.T) {
		parent := filepath.Join(objectsAlias, "scratch-parent")
		if err := os.Mkdir(parent, 0o700); err != nil {
			t.Fatal(err)
		}
		expectScratchParentRejected(t, fixture, parent)
	})
}

func TestUC05MaterializeModelInputCanonicalizesScratchSymlinkAncestor(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	parent := t.TempDir()
	aliasBase := t.TempDir()
	alias := filepath.Join(aliasBase, "scratch-link")
	if err := os.Symlink(parent, alias); err != nil {
		t.Fatal(err)
	}
	scratchParent := filepath.Join(alias, "provider")
	if err := os.Mkdir(scratchParent, 0o700); err != nil {
		t.Fatal(err)
	}
	input, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, scratchParent)
	if err != nil {
		t.Fatalf("materialize through a symlinked temporary ancestor: %v", err)
	}
	if !pc13PathWithin(parent, input.SnapshotRoot) {
		t.Fatalf("materialized root %q is not under canonical scratch parent %q", input.SnapshotRoot, parent)
	}
	if err := input.Close(); err != nil {
		t.Fatalf("close canonicalized materialized root: %v", err)
	}
}

func TestUC05MaterializeModelInputRejectsUnverifiedConfiguredWorktree(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	worktree := t.TempDir()
	gitAt(t, pinnedGitExecutable, fixture.repository.workTree, "config", "core.worktree", worktree)
	parent := t.TempDir()
	if _, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parent); err == nil {
		t.Fatal("materialized input without establishing the configured Git worktree boundary")
	}
	assertEmptyDirectory(t, parent)
}

func TestUC05MaterializeModelInputRejectsMalformedTreeObjects(t *testing.T) {
	for _, scenario := range []string{"root is blob", "ancestor is blob", "duplicate ancestor names"} {
		t.Run(scenario, func(t *testing.T) {
			repository := newImmutableGitRepo(t, "malformed-model-tree")
			var rootTree string
			switch scenario {
			case "root is blob":
				rootTree = makeRawBlob(t, repository, "not a tree\n")
			case "ancestor is blob":
				blob := makeRawBlob(t, repository, "not a tree\n")
				rootTree = makeRawTree(t, repository, makeRawTreeEntry(t, repository, "40000", "model", blob))
			case "duplicate ancestor names":
				first := makeRawBlob(t, repository, "package Entry { item def First; }\n")
				second := makeRawBlob(t, repository, "package Entry { item def Second; }\n")
				firstModel := makeRawTree(t, repository, makeRawTreeEntry(t, repository, "100644", "system_model.sysml", first))
				secondModel := makeRawTree(t, repository, makeRawTreeEntry(t, repository, "100644", "system_model.sysml", second))
				rootTree = makeRawTree(t, repository,
					makeRawTreeEntry(t, repository, "40000", "model", firstModel),
					makeRawTreeEntry(t, repository, "40000", "model", secondModel))
			}
			commit := makeRawCommit(t, repository, rootTree)
			reader, scope := newMaterializationScope(t, repository, "malformed-tree", "release:malformed", commit)
			parent := t.TempDir()
			input, err := reader.MaterializeModelInput(context.Background(), scope, materializationEntry, parent)
			if err == nil {
				if input != nil {
					_ = input.Close()
				}
				t.Fatalf("accepted malformed Git tree scenario %q", scenario)
			}
			assertEmptyDirectory(t, parent)
		})
	}
}

func TestUC05MaterializeModelInputSourceGenerationReceiptUsesCommitA(t *testing.T) {
	fixture := newPC13SourceGenerationFixture(t)
	parent := t.TempDir()
	input, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, pc13SourceGenerationEntry, parent)
	if err != nil {
		t.Fatalf("materialize registered commit A: %v", err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			_ = input.Close()
		}
	})
	logicPath := filepath.Join(input.SnapshotRoot, "model", "logic.sysml")
	logicContents, err := os.ReadFile(logicPath)
	if err != nil || !bytes.Equal(logicContents, fixture.filesA["model/logic.sysml"]) || bytes.Contains(logicContents, []byte("left or right")) {
		t.Fatalf("materialized logic source is not commit A: %q %v", logicContents, err)
	}
	if hasMaterializedPath(input, "model/added.sysml") {
		t.Fatal("commit B-only model source leaked into commit A materialization")
	}
	result := inspectMaterializedSourceGeneration(t, input)
	if result.Scope != fixture.scope || result.Blocker != nil || result.SourceGeneration == nil || result.SourceGenerationReadFailure != nil {
		blocker := "<nil>"
		if result.Blocker != nil {
			blocker = *result.Blocker
		}
		t.Fatalf("source generation result blocker=%q receipt=%+v readFailure=%+v, want the commit A typed receipt", blocker, result.SourceGeneration, result.SourceGenerationReadFailure)
	}
	receipt := result.SourceGeneration
	wantSelection := contracts.BoundModelSelection{Scope: fixture.scope, ModelEntry: pc13SourceGenerationEntry}
	if receipt.Selection != wantSelection {
		t.Fatalf("source generation selection = %+v, want %+v", receipt.Selection, wantSelection)
	}
	var logic *contracts.SourceDeclaration
	for _, unit := range receipt.Units {
		for i := range unit.Declarations {
			declaration := &unit.Declarations[i]
			if declaration.QualifiedName == "Logic::Ready" {
				logic = declaration
			}
			if declaration.Body != nil && declaration.Body.Value != nil && *declaration.Body.Value == "or" {
				t.Fatalf("commit B literal leaked into source generation receipt: %+v", declaration)
			}
		}
	}
	if logic == nil || logic.Body == nil || logic.Body.Form != contracts.SourceExpressionFormModelOperator || logic.Body.Value == nil || *logic.Body.Value != "and" || len(logic.Body.Operands) != 2 {
		t.Fatalf("Logic::Ready receipt body = %+v, want commit A Boolean and expression", logic)
	}
	if err := input.Close(); err != nil {
		t.Fatalf("retire source root after ModelAdapter stopped: %v", err)
	}
	closed = true
}

func TestUC05MaterializeModelInputRejectsRootReplacementDuringBlobRead(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	ready := filepath.Join(t.TempDir(), "blob-read-started")
	release := filepath.Join(t.TempDir(), "continue-blob-read")
	gitWrapper := materializationGitReadBarrier(t, ready, release)
	reader, scope := newMaterializationScopeWithGit(t, fixture.repository, "replacement-model", "release:replacement", fixture.commitA, gitWrapper)
	parent := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	type materializeResult struct {
		input *repositoryAdapter.MaterializedModelInput
		err   error
	}
	done := make(chan materializeResult, 1)
	go func() {
		input, err := reader.MaterializeModelInput(ctx, scope, materializationEntry, parent)
		done <- materializeResult{input: input, err: err}
	}()
	finished := false
	cleaned := false
	root, moved := "", ""
	t.Cleanup(func() {
		if !finished {
			cancel()
			select {
			case result := <-done:
				finished = true
				if result.input != nil {
					_ = result.input.Close()
				}
			case <-time.After(5 * time.Second):
			}
		}
		if cleaned {
			return
		}
		if root == "" {
			if entries, err := os.ReadDir(parent); err == nil {
				for _, entry := range entries {
					if strings.HasPrefix(entry.Name(), "syseng-model-input-") {
						root = filepath.Join(parent, entry.Name())
						break
					}
				}
			}
		}
		for _, path := range []string{moved, root} {
			if path != "" {
				if _, err := os.Lstat(path); err == nil {
					makeWritableTree(t, path)
					_ = os.RemoveAll(path)
				}
			}
		}
	})
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		select {
		case result := <-done:
			finished = true
			t.Fatalf("materialization ended before its blob read: input=%v err=%v", result.input, result.err)
		default:
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("materializer did not reach its committed blob read")
		}
		time.Sleep(10 * time.Millisecond)
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 1 {
		t.Fatalf("materialized scratch entries = %v, %v; want one private root", entries, err)
	}
	root = filepath.Join(parent, entries[0].Name())
	moved = filepath.Join(parent, "moved-owned-root")
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(root, "preserve-me")
	if err := os.WriteFile(sentinel, []byte("replacement"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(release, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-done:
		finished = true
		if result.input != nil {
			_ = result.input.Close()
		}
		if result.err == nil {
			t.Fatal("materializer returned a root path after its owned root was replaced")
		}
	case <-ctx.Done():
		t.Fatalf("materializer did not stop after the read barrier was released: %v", ctx.Err())
	}
	if got, err := os.ReadFile(sentinel); err != nil || string(got) != "replacement" {
		t.Fatalf("materializer changed or removed the replacement root: %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(moved, "model", "system_model.sysml")); err != nil {
		t.Fatalf("original owned root was not completed under its moved name: %v", err)
	}
	makeWritableTree(t, moved)
	if err := os.RemoveAll(moved); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	cleaned = true
}

func newPC13SourceGenerationFixture(t *testing.T) uc05ModelFixture {
	t.Helper()
	repository := newImmutableGitRepo(t, "source-generation-materialization")
	filesA := map[string][]byte{
		"model/client.sysml": []byte(`package Client {
    private import ScalarValues::Boolean;
    private import Logic::Ready;
    calc def Use {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = Ready(left, right);
    }
}
`),
		"model/logic.sysml": []byte(`package Logic {
    private import ScalarValues::Boolean;
    calc def Ready {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = left and right;
    }
}
`),
		"outside/additional.sysml": []byte("package Outside { item def Excluded; }\n"),
	}
	for path, contents := range filesA {
		writeImmutableGitFile(t, repository.workTree, path, contents)
	}
	gitAt(t, pinnedGitExecutable, repository.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, repository.workTree, "commit", "-q", "-m", "source-generation A")
	commitA := gitText(t, pinnedGitExecutable, repository.workTree, "rev-parse", "HEAD")
	reader, scope := newMaterializationScope(t, repository, "source-generation", "release:source-generation", commitA)
	filesB := map[string][]byte{
		"model/logic.sysml": []byte(strings.ReplaceAll(string(filesA["model/logic.sysml"]), "left and right", "left or right")),
		"model/added.sysml": []byte("package Added { item def LaterCommit; }\n"),
	}
	for path, contents := range filesB {
		writeImmutableGitFile(t, repository.workTree, path, contents)
	}
	gitAt(t, pinnedGitExecutable, repository.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, repository.workTree, "commit", "-q", "-m", "source-generation B")
	commitB := gitText(t, pinnedGitExecutable, repository.workTree, "rev-parse", "HEAD")
	if commitA == commitB || scope.SnapshotId != commitA {
		t.Fatalf("selected source-generation scope=%+v commitA=%s commitB=%s", scope, commitA, commitB)
	}
	return uc05ModelFixture{repository: repository, reader: reader, scope: scope, filesA: filesA, commitA: commitA, commitB: commitB}
}

func TestUC05MaterializedInputCloseReportsMovedRoot(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	parent := t.TempDir()
	input, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parent)
	if err != nil {
		t.Fatalf("materialize model input: %v", err)
	}
	moved := filepath.Join(parent, "moved-owned-root")
	if err := os.Rename(input.SnapshotRoot, moved); err != nil {
		t.Fatal(err)
	}
	if err := input.Close(); err == nil {
		t.Fatal("close treated the missing root path as proof of retirement")
	}
	if _, err := os.Stat(filepath.Join(moved, "model", "system_model.sysml")); err != nil {
		t.Fatalf("unverified moved root was removed: %v", err)
	}
	makeWritableTree(t, moved)
	if err := os.RemoveAll(moved); err != nil {
		t.Fatalf("remove the test-owned moved root: %v", err)
	}
}

func TestUC05MaterializedInputCloseWaitsForProviderAndDescendant(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	parent, err := os.MkdirTemp("/private/tmp", "uc05-lifecycle-input-")
	if err != nil {
		t.Fatal(err)
	}
	output, err := os.MkdirTemp("/private/tmp", "uc05-lifecycle-output-")
	if err != nil {
		_ = os.RemoveAll(parent)
		t.Fatal(err)
	}
	input, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parent)
	if err != nil {
		_ = os.RemoveAll(parent)
		_ = os.RemoveAll(output)
		t.Fatalf("materialize model input: %v", err)
	}
	profile := writeMaterializationSandbox(t, output, input.SnapshotRoot)
	ready := filepath.Join(output, "provider-ready")
	stop := filepath.Join(output, "provider-stop")
	descendantPIDFile := filepath.Join(output, "descendant.pid")
	descendantReaped := filepath.Join(output, "descendant-reaped")
	cmd := exec.Command("/usr/bin/sandbox-exec", "-f", profile, os.Args[0], "-test.run=^TestUC05MaterializedInputLifecycleChild$")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = replaceEnvironment(os.Environ(), map[string]string{
		"TMPDIR":                  output,
		"UC05_LIFECYCLE_CHILD":    "1",
		"UC05_LIFECYCLE_ROOT":     input.SnapshotRoot,
		"UC05_LIFECYCLE_PROJECT":  fixture.scope.ProjectId,
		"UC05_LIFECYCLE_SNAPSHOT": fixture.scope.SnapshotId,
		"UC05_LIFECYCLE_OUTPUT":   output,
	})
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	providerDone := make(chan error, 1)
	providerStarted, providerReaped, inputClosed, scratchRemoved, descendantStopped := false, false, false, false, false
	var descendantPID int
	t.Cleanup(func() {
		_ = os.WriteFile(stop, nil, 0o600)
		if providerStarted && !providerReaped {
			select {
			case <-providerDone:
				providerReaped = true
			case <-time.After(5 * time.Second):
				_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
				<-providerDone
				providerReaped = true
			}
		}
		if providerStarted && !reapProviderProcessGroup(cmd.Process.Pid, 5*time.Second) {
			t.Errorf("provider process group %d remains; leaving its input root intact", cmd.Process.Pid)
			return
		}
		if descendantPID == 0 {
			if contents, err := os.ReadFile(descendantPIDFile); err == nil {
				_, _ = fmt.Sscan(string(contents), &descendantPID)
			}
		}
		if _, err := os.Stat(descendantReaped); err == nil {
			descendantStopped = true
		}
		if descendantPID > 0 && !descendantStopped && syscall.Kill(descendantPID, 0) == nil {
			_ = syscall.Kill(descendantPID, syscall.SIGKILL)
			if !waitForProcessExit(descendantPID, 5*time.Second) {
				t.Errorf("controlled descendant %d remained alive; leaving its input root intact", descendantPID)
				return
			}
		}
		if !inputClosed {
			if err := input.Close(); err != nil {
				t.Errorf("retire input during lifecycle cleanup: %v", err)
				return
			}
			inputClosed = true
		}
		if !scratchRemoved {
			_ = os.Remove(parent)
			_ = os.RemoveAll(output)
			scratchRemoved = true
		}
	})
	if err := cmd.Start(); err != nil {
		t.Fatalf("start confined ModelAdapter provider: %v", err)
	}
	providerStarted = true
	go func() { providerDone <- cmd.Wait() }()
	deadline := time.Now().Add(60 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		select {
		case err := <-providerDone:
			providerReaped = true
			t.Fatalf("provider stopped before the lifecycle hold: %v\nstdout=%s\nstderr=%s", err, stdout.String(), stderr.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("provider did not reach the lifecycle hold")
		}
		time.Sleep(10 * time.Millisecond)
	}
	pidBytes, err := os.ReadFile(descendantPIDFile)
	if err != nil {
		t.Fatal(err)
	}
	descendantPID, err = strconv.Atoi(strings.TrimSpace(string(pidBytes)))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(descendantPID, 0); err != nil {
		t.Fatalf("controlled descendant is not alive before provider stop: %v", err)
	}
	if _, err := os.Stat(input.SnapshotRoot); err != nil {
		t.Fatalf("materialized root disappeared while provider and descendant are alive: %v", err)
	}
	if err := os.WriteFile(stop, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-providerDone:
		providerReaped = true
		if err != nil {
			t.Fatalf("reap confined ModelAdapter provider: %v\nstdout=%s\nstderr=%s", err, stdout.String(), stderr.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("provider did not stop after releasing its descendant")
	}
	if _, err := os.Stat(descendantReaped); err != nil {
		t.Fatalf("provider exited before its controlled descendant was waited: %v", err)
	}
	if syscall.Kill(descendantPID, 0) == nil {
		t.Fatal("controlled descendant remained alive after provider exit")
	}
	if !waitForProcessGroupExit(cmd.Process.Pid, 5*time.Second) {
		t.Fatal("provider process group remained alive after its descendants were reaped")
	}
	descendantStopped = true
	if err := input.Close(); err != nil {
		t.Fatalf("retire root after provider and descendant were reaped: %v", err)
	}
	inputClosed = true
	if _, err := os.Stat(input.SnapshotRoot); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("materialized root remains after close: %v", err)
	}
	_ = os.Remove(parent)
	_ = os.RemoveAll(output)
	scratchRemoved = true
}

func TestUC05MaterializedInputLifecycleChild(t *testing.T) {
	if os.Getenv("UC05_LIFECYCLE_CHILD") != "1" {
		return
	}
	scope := contracts.EvidenceScope{ProjectId: os.Getenv("UC05_LIFECYCLE_PROJECT"), SnapshotId: os.Getenv("UC05_LIFECYCLE_SNAPSHOT")}
	if err := loadMaterializedModel(t, os.Getenv("UC05_LIFECYCLE_ROOT"), scope); err != nil {
		t.Fatal(err)
	}
	child := exec.Command("/bin/sleep", "60")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	output := os.Getenv("UC05_LIFECYCLE_OUTPUT")
	if err := os.WriteFile(filepath.Join(output, "descendant.pid"), []byte(strconv.Itoa(child.Process.Pid)), 0o600); err != nil {
		_ = child.Process.Kill()
		_ = child.Wait()
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "provider-ready"), nil, 0o600); err != nil {
		_ = child.Process.Kill()
		_ = child.Wait()
		t.Fatal(err)
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(output, "provider-stop")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_ = child.Process.Kill()
			_ = child.Wait()
			t.Fatal("provider lifecycle hold timed out")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("controlled descendant exited without being killed")
	}
	if err := os.WriteFile(filepath.Join(output, "descendant-reaped"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func inspectMaterializedSourceGeneration(t *testing.T, input *repositoryAdapter.MaterializedModelInput) contracts.ModelEvidenceResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	requests := make(chan contracts.ModelEvidenceCall)
	results := make(chan contracts.ModelEvidenceResult)
	exchange := contracts.EvidenceExchange{InvocationId: "materialized-source-generation", RequestId: "inspect-a"}
	done := make(chan error, 1)
	go func() {
		done <- (modeladapter.Adapter{SysML: pinnedMaterializationSysML, Scope: input.Scope, SnapshotRoot: input.SnapshotRoot}).Run(ctx, contracts.ModelEvidencePort{
			Request: requests, Result: results,
		})
	}()
	select {
	case requests <- contracts.ModelEvidenceCall{Scope: input.Scope, ModelEntry: input.ModelEntry, Operation: contracts.ModelEvidenceOperationInspectSourceGeneration, Exchange: &exchange}:
	case <-ctx.Done():
		t.Fatalf("send source-generation request: %v", ctx.Err())
	}
	var result contracts.ModelEvidenceResult
	select {
	case result = <-results:
	case <-ctx.Done():
		t.Fatalf("receive source-generation receipt: %v", ctx.Err())
	}
	close(requests)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("stop ModelAdapter: %v", err)
		}
	case <-ctx.Done():
		t.Fatalf("ModelAdapter did not stop: %v", ctx.Err())
	}
	return result
}

func hasMaterializedPath(input *repositoryAdapter.MaterializedModelInput, wanted string) bool {
	for _, file := range input.Files {
		if file.Path == wanted {
			return true
		}
	}
	return false
}

func requireSameFilesystemObject(t *testing.T, existing, candidate string) {
	t.Helper()
	existingInfo, err := os.Stat(existing)
	if err != nil {
		t.Fatal(err)
	}
	candidateInfo, err := os.Stat(candidate)
	if errors.Is(err, fs.ErrNotExist) {
		t.Skipf("filesystem preserves distinct paths %q and %q", existing, candidate)
	}
	if err != nil {
		t.Fatalf("stat alias %q for %q: %v", candidate, existing, err)
	}
	if !os.SameFile(existingInfo, candidateInfo) {
		t.Skipf("filesystem does not alias %q and %q", existing, candidate)
	}
	t.Logf("physical alias: %s and %s", existing, candidate)
}

func pc13PathWithin(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && (relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))))
}

func expectScratchParentRejected(t *testing.T, fixture uc05ModelFixture, parent string) {
	t.Helper()
	input, err := fixture.reader.MaterializeModelInput(context.Background(), fixture.scope, materializationEntry, parent)
	if err == nil {
		if input != nil {
			_ = input.Close()
		}
		t.Fatalf("accepted scratch parent physically inside the registered repository: %q", parent)
	}
	assertEmptyDirectory(t, parent)
}

func writeMaterializationSandbox(t *testing.T, output, inputRoot string) string {
	t.Helper()
	profile := filepath.Join(output, "provider-lifecycle.sb")
	rules := []string{"(version 1)", "(allow default)", fmt.Sprintf("(deny file-write* (subpath %q))", inputRoot)}
	for ancestor := inputRoot; ; ancestor = filepath.Dir(ancestor) {
		rules = append(rules, fmt.Sprintf("(deny file-write* (literal %q))", ancestor))
		if filepath.Dir(ancestor) == ancestor {
			break
		}
	}
	if err := os.WriteFile(profile, []byte(strings.Join(rules, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return profile
}

func replaceEnvironment(existing []string, updates map[string]string) []string {
	result := make([]string, 0, len(existing)+len(updates))
	for _, value := range existing {
		key, _, _ := strings.Cut(value, "=")
		if _, replace := updates[key]; !replace {
			result = append(result, value)
		}
	}
	for key, value := range updates {
		result = append(result, key+"="+value)
	}
	return result
}

func waitForProcessExit(pid int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}

func reapProviderProcessGroup(pgid int, timeout time.Duration) bool {
	if waitForProcessGroupExit(pgid, 100*time.Millisecond) {
		return true
	}
	_ = syscall.Kill(-pgid, syscall.SIGKILL)
	return waitForProcessGroupExit(pgid, timeout)
}

func waitForProcessGroupExit(pgid int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH) {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH)
}

func makeRawTree(t *testing.T, repository immutableGitRepo, rows ...[]byte) string {
	t.Helper()
	var tree []byte
	for _, row := range rows {
		tree = append(tree, row...)
	}
	return strings.TrimSpace(string(gitInputAt(t, pinnedGitExecutable, repository.workTree, tree, "hash-object", "--literally", "-w", "-t", "tree", "--stdin")))
}

func makeRawTreeEntry(t *testing.T, repository immutableGitRepo, mode, name, blob string) []byte {
	t.Helper()
	objectID, err := hex.DecodeString(blob)
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte(fmt.Sprintf("%s %s\x00", mode, name)), objectID...)
}

func makeRawCommit(t *testing.T, repository immutableGitRepo, treeID string) string {
	t.Helper()
	commit := []byte(fmt.Sprintf("tree %s\nauthor Syseng Test <test@example.invalid> 1 +0000\ncommitter Syseng Test <test@example.invalid> 1 +0000\n\nmalformed tree fixture\n", treeID))
	return strings.TrimSpace(string(gitInputAt(t, pinnedGitExecutable, repository.workTree, commit, "hash-object", "-w", "-t", "commit", "--stdin")))
}

func makeRawBlob(t *testing.T, repository immutableGitRepo, content string) string {
	t.Helper()
	return strings.TrimSpace(string(gitInputAt(t, pinnedGitExecutable, repository.workTree, []byte(content), "hash-object", "-w", "--stdin")))
}

func materializationGitReadBarrier(t *testing.T, ready, release string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "git-read-barrier")
	script := fmt.Sprintf("#!/usr/bin/python3\nimport os,sys,time\na=sys.argv[1:]\nif 'cat-file' in a and a[a.index('cat-file')+1:a.index('cat-file')+2]==['blob']:\n open(%q,'wb').close()\n while not os.path.exists(%q): time.sleep(0.01)\nos.execv(%q,[%q,*a])\n", ready, release, pinnedGitExecutable, pinnedGitExecutable)
	if err := os.WriteFile(name, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(name, 0o700); err != nil {
		t.Fatal(err)
	}
	return name
}

func waitForMaterializationReady(path string, done <-chan error, t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		select {
		case err := <-done:
			t.Fatalf("provider exited before becoming ready: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("provider did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
