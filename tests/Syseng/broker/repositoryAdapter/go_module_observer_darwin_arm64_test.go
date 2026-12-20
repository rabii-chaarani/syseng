//go:build darwin && arm64

package repositoryAdapter_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestObserveGoModuleReadsNearestCommittedManifest(t *testing.T) {
	workspace, reader, selection := newGoModuleObserverFixture(t, map[string]string{
		"go.mod":                             "module example.invalid/outer\n\ngo 1.27\n",
		"service/go.mod":                     "module example.invalid/nested\n\ngo 1.27\nrequire example.invalid/offline v1.0.0\n",
		"service/broken/go.mod":              "module example.invalid/not-returned\n\nunknown_directive line\n",
		"service/badpath/go.mod":             "module \"bad path\"\n\ngo 1.27\n",
		"service/nomodule/go.mod":            "go 1.27\n",
		"service/quoted/go.mod":              "module \"example.invalid/unterminated\n",
		"service/comments/go.mod":            "module example.invalid/comments\n/* invalid block */\n",
		"service/retract/go.mod":             "module example.invalid/retract\nretract [v1.0.0 v1.1.0]\n",
		"service/replacement/go.mod":         "module example.invalid/replacement\nreplace example.invalid/dependency => ../local v1.0.0\n",
		"service/query/go.mod":               "module example.invalid/query\n\ngo 1.27\nrequire example.invalid/offline main\n",
		"service/toolchain/go.mod":           "module example.invalid/newer\n\ngo 1.99.0\n",
		"case/Go.mod":                        "module example.invalid/case-alias\n\ngo 1.27\n",
		"service/not-regular/go.mod/ignored": "not a manifest",
	})
	writeImmutableGitFile(t, workspace.workTree, "service/go.mod", []byte("module example.invalid/moving-branch\n\ngo 1.27\n"))
	gitAt(t, pinnedGitExecutable, workspace.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, workspace.workTree, "commit", "-q", "-m", "move the selected branch")
	if gitText(t, pinnedGitExecutable, workspace.workTree, "rev-parse", "HEAD") == selection.Scope.SnapshotId {
		t.Fatal("fixture branch did not move away from the registered commit")
	}

	tool := nativeGoModuleTool(t)
	t.Setenv("TMPDIR", workspace.workTree)
	requireNoWrites := observeModuleProjectWrites(t, workspace.workTree)
	before := immutableGitTreeState(t, workspace.workTree)
	for _, test := range []struct {
		name, directory, moduleRoot, modulePath string
		status                                  contracts.GoModuleStatus
	}{
		{"nearest nested module", "service/new/package", "service", "example.invalid/nested", contracts.GoModuleStatusResolved},
		{"outer module", "future/output", ".", "example.invalid/outer", contracts.GoModuleStatusResolved},
		{"root directory", ".", ".", "example.invalid/outer", contracts.GoModuleStatusResolved},
		{"case-exact miss", "case/generated", ".", "example.invalid/outer", contracts.GoModuleStatusResolved},
		{"invalid nearest blocks parent", "service/broken/new", "", "", contracts.GoModuleStatusUnavailable},
		{"malformed module path blocks parent", "service/badpath/new", "", "", contracts.GoModuleStatusUnavailable},
		{"missing module directive blocks parent", "service/nomodule/new", "", "", contracts.GoModuleStatusUnavailable},
		{"unterminated quoted module blocks parent", "service/quoted/new", "", "", contracts.GoModuleStatusUnavailable},
		{"unsupported comment blocks parent", "service/comments/new", "", "", contracts.GoModuleStatusUnavailable},
		{"invalid retract blocks parent", "service/retract/new", "", "", contracts.GoModuleStatusUnavailable},
		{"invalid replacement blocks parent", "service/replacement/new", "", "", contracts.GoModuleStatusUnavailable},
		{"offline dependency resolution is a provider fault", "service/query/new", "", "", ""},
		{"newer toolchain is a provider fault", "service/toolchain/new", "", "", ""},
		{"non-regular manifest is a provider fault", "service/not-regular/new", "", "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := newGoModuleRequest(selection, test.directory)
			result := exchangeGoModuleCall(t, request, func(ctx context.Context, call contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
				return reader.ObserveGoModule(ctx, call, tool)
			})
			if test.status == "" {
				requireGoModuleFailure(t, result)
				return
			}
			if result.Scope != request.Scope || result.Exchange == nil || *result.Exchange != *request.Exchange ||
				result.GoModule == nil || result.GoModule.Status != test.status || result.GoModule.PackageDirectory != test.directory ||
				result.GraphGeneration != nil || len(result.Gaps) != 0 {
				t.Fatalf("unexpected bound module receipt: %+v", result)
			}
			module := result.GoModule
			if test.status == contracts.GoModuleStatusUnavailable {
				if module.Gap == nil || !strings.Contains(*module.Gap, "nearest committed go.mod is invalid") ||
					module.Root != nil || module.ModulePath != nil {
					t.Fatalf("invalid nearest manifest did not retain its own gap: %+v", module)
				}
				return
			}
			if module.Root == nil || *module.Root != test.moduleRoot || module.ModulePath == nil || *module.ModulePath != test.modulePath || module.Gap != nil {
				t.Fatalf("module from the registered commit does not match %s at %s: %+v", test.modulePath, test.moduleRoot, module)
			}
		})
	}
	requireNoWrites()
	if !reflect.DeepEqual(immutableGitTreeState(t, workspace.workTree), before) {
		t.Fatal("native module observer modified repository or worktree contents")
	}
	entries, err := os.ReadDir(tool.ScratchRoot)
	if err != nil || len(entries) != 0 {
		t.Fatalf("native module observer did not retire its private scratch: %v, %v", entries, err)
	}
}

func TestObserveGoModuleSeparatesVerifiedAbsenceFromFailedRead(t *testing.T) {
	workspace, reader, selection := newGoModuleObserverFixture(t, nil)
	tool := nativeGoModuleTool(t)
	request := newGoModuleRequest(selection, "new/package")
	observe := func(ctx context.Context, call contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
		return reader.ObserveGoModule(ctx, call, tool)
	}
	missing := exchangeGoModuleCall(t, request, observe)
	if missing.GoModule == nil || missing.GoModule.Status != contracts.GoModuleStatusUnavailable || missing.GoModule.Gap == nil ||
		!strings.Contains(*missing.GoModule.Gap, "no enclosing go.mod") || len(missing.Gaps) != 0 {
		t.Fatalf("an exact committed absence did not produce the attributable gap: %+v", missing)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if result, err := reader.ObserveGoModule(ctx, request, tool); err == nil || result.GoModule != nil {
		t.Fatalf("canceled module read supplied typed evidence: %+v %v", result, err)
	}
	gitDir := filepath.Join(workspace.workTree, ".git")
	if err := os.Rename(gitDir, filepath.Join(workspace.workTree, "unavailable-gitdir")); err != nil {
		t.Fatal(err)
	}
	requireGoModuleFailure(t, exchangeGoModuleCall(t, request, observe))
}

func TestObserveGoModuleDoesNotTreatToolOrScratchFaultsAsManifestGaps(t *testing.T) {
	workspace, reader, selection := newGoModuleObserverFixture(t, map[string]string{"go.mod": "module example.invalid/real\n"})
	valid := nativeGoModuleTool(t)
	invalidDigest := valid
	invalidDigest.SHA256 = strings.Repeat("0", 64)
	projectScratch := valid
	projectScratch.ScratchRoot = workspace.workTree
	nonExecutable := valid
	nonExecutable.Executable = filepath.Join(t.TempDir(), "go")
	invalidBinary := []byte("fixture that cannot execute\x00")
	if err := os.WriteFile(nonExecutable.Executable, invalidBinary, 0o700); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(invalidBinary)
	nonExecutable.SHA256 = hex.EncodeToString(digest[:])
	for _, test := range []struct {
		name string
		tool repositoryAdapter.GoModuleTool
	}{
		{"unverified tool", invalidDigest}, {"scratch in selected project", projectScratch}, {"process launch failure", nonExecutable},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := newGoModuleRequest(selection, "projected")
			requireGoModuleFailure(t, exchangeGoModuleCall(t, request, func(ctx context.Context, call contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
				return reader.ObserveGoModule(ctx, call, test.tool)
			}))
		})
	}
}

func newGoModuleObserverFixture(t *testing.T, files map[string]string) (immutableGitRepo, *repositoryAdapter.ImmutableGitReader, contracts.BoundModelSelection) {
	t.Helper()
	workspace := newImmutableGitRepo(t, "module-observer")
	writeImmutableGitFile(t, workspace.workTree, "model/entry.sysml", []byte("package Example { part def Root; }\n"))
	for name, contents := range files {
		writeImmutableGitFile(t, workspace.workTree, name, []byte(contents))
	}
	gitAt(t, pinnedGitExecutable, workspace.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, workspace.workTree, "commit", "-q", "-m", "immutable module observation")
	commit := gitText(t, pinnedGitExecutable, workspace.workTree, "rev-parse", "HEAD")
	reader, err := repositoryAdapter.NewImmutableGitReader(pinnedGitExecutable, []repositoryAdapter.GitSnapshotRegistration{{
		ProjectID: "module-provider-project", SelectionKey: "module-evidence-source", GitDir: filepath.Join(workspace.workTree, ".git"), CommitID: commit,
	}})
	if err != nil {
		t.Fatal(err)
	}
	call := contracts.RepositorySelectionResolutionCall{
		Exchange: contracts.EvidenceExchange{InvocationId: "module-provider", RequestId: "verify-repository"},
		Caller: sysengcontracts.AuthenticatedCaller{
			PrincipalId: "module-agent", ProjectId: "module-provider-project", Role: sysengcontracts.CallerRoleAgent,
		},
		SnapshotKey: "module-evidence-source",
	}
	scope, err := reader.ResolveSelection(context.Background(), call)
	if err != nil {
		t.Fatal(err)
	}
	return workspace, reader, contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/entry.sysml"}
}

func nativeGoModuleTool(t *testing.T) repositoryAdapter.GoModuleTool {
	t.Helper()
	executable, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(data)
	return repositoryAdapter.GoModuleTool{Executable: executable, SHA256: hex.EncodeToString(hash[:]), ScratchRoot: t.TempDir()}
}

func newGoModuleRequest(selection contracts.BoundModelSelection, directory string) contracts.RepositoryEvidenceCall {
	return contracts.RepositoryEvidenceCall{
		Scope: selection.Scope, UseCaseId: "UC05", RelatedModel: &selection, GoPackageDirectory: &directory,
		Exchange: &contracts.EvidenceExchange{InvocationId: "module-provider", RequestId: directory},
	}
}

func requireGoModuleFailure(t *testing.T, result contracts.RepositoryEvidenceResult) {
	t.Helper()
	if result.GoModule != nil || len(result.Gaps) == 0 || result.GraphGeneration != nil {
		t.Fatalf("provider fault supplied module evidence: %+v", result)
	}
}

func TestObserveGoModuleRejectsScratchAliasingTheRepository(t *testing.T) {
	workspace, reader, selection := newGoModuleObserverFixture(t, map[string]string{"go.mod": "module example.invalid/real\n"})
	alias := filepath.Join(filepath.Dir(workspace.workTree), strings.ToUpper(filepath.Base(workspace.workTree)))
	aliased, err := os.Stat(alias)
	if os.IsNotExist(err) {
		t.Skip("fixture filesystem is case-sensitive")
	}
	if err != nil {
		t.Fatal(err)
	}
	project, err := os.Stat(workspace.workTree)
	if err != nil || !os.SameFile(project, aliased) {
		t.Fatalf("test alias does not identify the repository: %v", err)
	}
	child := filepath.Join(workspace.workTree, "scratch")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatal(err)
	}
	tool := nativeGoModuleTool(t)
	tool.ScratchRoot = filepath.Join(alias, "scratch")
	requireNoWrites := observeModuleProjectWrites(t, workspace.workTree)
	result, err := reader.ObserveGoModule(context.Background(), newGoModuleRequest(selection, "."), tool)
	requireNoWrites()
	if err == nil || result.GoModule != nil || !strings.Contains(err.Error(), "inside the registered repository") {
		t.Fatalf("scratch through a repository alias was admitted: result=%+v err=%v", result, err)
	}
}

func TestObserveGoModuleAcceptsAnAliasOfExternalScratch(t *testing.T) {
	_, reader, selection := newGoModuleObserverFixture(t, map[string]string{"go.mod": "module example.invalid/real\n"})
	root := t.TempDir()
	scratch := filepath.Join(root, "real-scratch")
	if err := os.Mkdir(scratch, 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "REAL-SCRATCH")
	if _, err := os.Stat(alias); os.IsNotExist(err) {
		t.Skip("fixture filesystem is case-sensitive")
	} else if err != nil {
		t.Fatal(err)
	}
	tool := nativeGoModuleTool(t)
	tool.ScratchRoot = alias
	result, err := reader.ObserveGoModule(context.Background(), newGoModuleRequest(selection, "."), tool)
	if err != nil || result.GoModule == nil || result.GoModule.ModulePath == nil || *result.GoModule.ModulePath != "example.invalid/real" {
		t.Fatalf("external scratch alias did not retain the committed module identity: %+v %v", result, err)
	}
}
