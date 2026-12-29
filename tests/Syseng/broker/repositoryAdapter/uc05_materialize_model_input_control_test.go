//go:build darwin && arm64

package repositoryAdapter_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const pinnedMaterializationSysML = "/opt/homebrew/bin/sysml"

type uc05ModelFixture struct {
	repository immutableGitRepo
	reader     *repositoryAdapter.ImmutableGitReader
	scope      contracts.EvidenceScope
	filesA     map[string][]byte
	commitA    string
	commitB    string
}

func newUC05ModelFixture(t *testing.T) uc05ModelFixture {
	t.Helper()
	fixture := newImmutableGitRepo(t, "materialization-control")
	filesA := map[string][]byte{
		"model/system_model.sysml":  []byte("package Entry { private import ScalarValues::Boolean; private import Logic::Ready; calc def Evaluate { return attribute result : Boolean = Ready(); } }\n"),
		"model/logic.sysml":         []byte("package Logic { private import ScalarValues::Boolean; calc def Ready { return attribute result : Boolean = true; } }\n"),
		"model/nested/unused.SYSML": []byte("package Decoy { item def Unreferenced; }\n"),
		"model/notes.txt":           []byte("not a model source\n"),
		"outside/additional.sysml":  []byte("package Outside { item def Excluded; }\n"),
	}
	for path, contents := range filesA {
		writeImmutableGitFile(t, fixture.workTree, path, contents)
	}
	gitAt(t, pinnedGitExecutable, fixture.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, fixture.workTree, "commit", "-q", "-m", "model input A")
	commitA := gitText(t, pinnedGitExecutable, fixture.workTree, "rev-parse", "HEAD")
	reader, err := repositoryAdapter.NewImmutableGitReader(pinnedGitExecutable, []repositoryAdapter.GitSnapshotRegistration{{
		ProjectID: "materialization-control", SelectionKey: "release:model-input", GitDir: filepath.Join(fixture.workTree, ".git"), CommitID: commitA,
	}})
	if err != nil {
		t.Fatalf("create registered Git reader: %v", err)
	}
	scope, err := reader.ResolveSelection(context.Background(), contracts.RepositorySelectionResolutionCall{
		Exchange:    contracts.EvidenceExchange{InvocationId: "materialization-control", RequestId: "resolve-a"},
		Caller:      identity.AuthenticatedCaller{PrincipalId: "control-agent", ProjectId: "materialization-control", Role: identity.CallerRoleAgent},
		SnapshotKey: "release:model-input",
	})
	if err != nil {
		t.Fatalf("resolve registered commit A: %v", err)
	}

	filesB := map[string][]byte{
		"model/logic.sysml": []byte(strings.ReplaceAll(string(filesA["model/logic.sysml"]), "= true", "= false")),
		"model/added.sysml": []byte("package Added { item def LaterCommit; }\n"),
	}
	for path, contents := range filesB {
		writeImmutableGitFile(t, fixture.workTree, path, contents)
	}
	gitAt(t, pinnedGitExecutable, fixture.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, fixture.workTree, "commit", "-q", "-m", "model input B")
	commitB := gitText(t, pinnedGitExecutable, fixture.workTree, "rev-parse", "HEAD")
	if commitB == commitA || scope != (contracts.EvidenceScope{ProjectId: "materialization-control", SnapshotId: commitA}) {
		t.Fatalf("resolved scope=%+v, commit A=%s, commit B=%s", scope, commitA, commitB)
	}
	return uc05ModelFixture{repository: fixture, reader: reader, scope: scope, filesA: filesA, commitA: commitA, commitB: commitB}
}

func TestUC05MaterializeModelInputFixtureControl(t *testing.T) {
	fixture := newUC05ModelFixture(t)
	reader, scope, filesA := fixture.reader, fixture.scope, fixture.filesA

	rows := committedModelInput(t, fixture.repository.workTree, filepath.Join(fixture.repository.workTree, ".git"), fixture.commitA)
	wantPaths := []string{"model/logic.sysml", "model/nested/unused.SYSML", "model/system_model.sysml"}
	gotPaths := make([]string, 0, len(rows))
	for _, row := range rows {
		gotPaths = append(gotPaths, row.path)
	}
	if !equalStrings(gotPaths, wantPaths) {
		t.Fatalf("commit A eligible model paths = %v, want %v", gotPaths, wantPaths)
	}

	root := filepath.Join(t.TempDir(), "provider-input")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.mode != "100644" {
			t.Fatalf("committed mode for %q = %s, want 100644", row.path, row.mode)
		}
		t.Logf("commit A source path=%s mode=%s blob=%s sha256=%s", row.path, row.mode, row.blob, row.sha256)
		got, err := reader.ReadFile(context.Background(), scope, row.path)
		if err != nil {
			t.Fatalf("read registered commit A path %q: %v", row.path, err)
		}
		if !bytes.Equal(got, row.contents) {
			t.Fatalf("reader bytes differ from commit A blob for %q", row.path)
		}
		digest := sha256.Sum256(got)
		if hex.EncodeToString(digest[:]) != row.sha256 {
			t.Fatalf("content hash changed for %q", row.path)
		}
		destination := filepath.Join(root, filepath.FromSlash(row.path))
		if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, got, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := os.ReadFile(filepath.Join(fixture.repository.workTree, "model", "logic.sysml")); err != nil || bytes.Equal(got, filesA["model/logic.sysml"]) {
		t.Fatalf("worktree did not move to commit B: content=%q err=%v", got, err)
	}
	if err := loadMaterializedModel(t, root, scope); err != nil {
		t.Fatalf("ModelAdapter could not load independently materialized commit A: %v", err)
	}
	if got := gitText(t, pinnedGitExecutable, fixture.repository.workTree, "rev-parse", "HEAD"); got != fixture.commitB {
		t.Fatalf("fixture HEAD changed during materialization: got %s, want %s", got, fixture.commitB)
	}
}

type committedModelFile struct {
	path, mode, blob, sha256 string
	contents                 []byte
}

func committedModelInput(t *testing.T, workTree, gitDir, commit string) []committedModelFile {
	t.Helper()
	rows := gitAt(t, pinnedGitExecutable, workTree, "--git-dir", gitDir,
		"--no-replace-objects", "--no-lazy-fetch", "--no-optional-locks", "--literal-pathspecs",
		"ls-tree", "-r", "-z", "--full-tree", commit+"^{tree}", "--", "model")
	var files []committedModelFile
	for _, record := range bytes.Split(rows, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		header, pathBytes, ok := bytes.Cut(record, []byte{'\t'})
		if !ok {
			t.Fatalf("malformed ls-tree record %q", record)
		}
		var mode, kind, blob string
		if _, err := fmt.Sscanf(string(header), "%s %s %s", &mode, &kind, &blob); err != nil {
			t.Fatalf("malformed ls-tree header %q: %v", header, err)
		}
		path := string(pathBytes)
		if !strings.EqualFold(filepath.Ext(path), ".sysml") {
			continue
		}
		if kind != "blob" || (mode != "100644" && mode != "100755") {
			t.Fatalf("eligible model path %q is not a regular committed blob: mode=%s type=%s", path, mode, kind)
		}
		contents := gitAt(t, pinnedGitExecutable, workTree, "--git-dir", gitDir, "cat-file", "blob", blob)
		hash := gitInputAt(t, pinnedGitExecutable, workTree, contents, "hash-object", "--stdin")
		if strings.TrimSpace(string(hash)) != blob {
			t.Fatalf("blob ID does not match bytes for %q: tree=%s hash-object=%s", path, blob, strings.TrimSpace(string(hash)))
		}
		digest := sha256.Sum256(contents)
		files = append(files, committedModelFile{path: path, mode: mode, blob: blob, sha256: hex.EncodeToString(digest[:]), contents: contents})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files
}

func gitInputAt(t *testing.T, executable, directory string, input []byte, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(executable, args...)
	cmd.Dir = directory
	cmd.Env = immutableGitTestEnvironment()
	cmd.Stdin = bytes.NewReader(input)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return output
}

func loadMaterializedModel(t *testing.T, root string, scope contracts.EvidenceScope) error {
	t.Helper()
	requests := make(chan contracts.ModelEvidenceCall)
	results := make(chan contracts.ModelEvidenceResult)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- (modeladapter.Adapter{SysML: pinnedMaterializationSysML, Scope: scope, SnapshotRoot: root}).Run(ctx, contracts.ModelEvidencePort{
			Request: requests, Result: results,
		})
	}()
	select {
	case requests <- contracts.ModelEvidenceCall{Scope: scope, ModelEntry: "model/system_model.sysml", Operation: contracts.ModelEvidenceOperationLoad}:
	case <-ctx.Done():
		return ctx.Err()
	}
	var loaded contracts.ModelEvidenceResult
	select {
	case loaded = <-results:
	case <-ctx.Done():
		return ctx.Err()
	}
	close(requests)
	select {
	case err := <-done:
		if err != nil {
			return err
		}
	case <-ctx.Done():
		return ctx.Err()
	}
	if loaded.Blocker != nil || loaded.Resolved == nil {
		blocker := "<nil>"
		if loaded.Blocker != nil {
			blocker = *loaded.Blocker
		}
		return fmt.Errorf("load result blocker=%q resolved=%+v", blocker, loaded.Resolved)
	}
	roots := make(map[string]bool, len(loaded.Resolved.RootNamespaces))
	for _, root := range loaded.Resolved.RootNamespaces {
		roots[root.ID] = true
	}
	for _, id := range []string{"Entry_ns", "Logic_ns", "Decoy_ns"} {
		if !roots[id] {
			return fmt.Errorf("loaded model omits %s namespace: %v", id, loaded.Resolved.RootNamespaces)
		}
	}
	if roots["Outside_ns"] {
		return fmt.Errorf("loaded model includes source outside the entry directory: %v", loaded.Resolved.RootNamespaces)
	}
	return nil
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func pathWithin(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && relative != "." && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
