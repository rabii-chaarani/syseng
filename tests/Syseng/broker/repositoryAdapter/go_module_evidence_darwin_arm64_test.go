//go:build darwin && arm64

package repositoryAdapter_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repositoryAdapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type repositoryObserver func(context.Context, contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error)

func TestRunReturnsNativeModuleEvidenceWithoutGraphGeneration(t *testing.T) {
	workspace := newImmutableGitRepo(t, "go-module-evidence")
	writeImmutableGitFile(t, workspace.workTree, "go.mod", []byte("module example.invalid/outer\n\ngo 1.27\n"))
	writeImmutableGitFile(t, workspace.workTree, "service/go.mod", []byte("module example.invalid/service\n\ngo 1.27\n"))
	writeImmutableGitFile(t, workspace.workTree, "model/entry.sysml", []byte("package Example { part def Root; }\n"))
	gitAt(t, pinnedGitExecutable, workspace.workTree, "add", "--all")
	gitAt(t, pinnedGitExecutable, workspace.workTree, "commit", "-q", "-m", "committed module fixture")
	commit := gitText(t, pinnedGitExecutable, workspace.workTree, "rev-parse", "HEAD")
	reader, err := repositoryAdapter.NewImmutableGitReader(pinnedGitExecutable, []repositoryAdapter.GitSnapshotRegistration{{
		ProjectID: "project-module", SelectionKey: "source-model", GitDir: filepath.Join(workspace.workTree, ".git"), CommitID: commit,
	}})
	if err != nil {
		t.Fatal(err)
	}
	selectionCall := &contracts.RepositorySelectionResolutionCall{
		Exchange: contracts.EvidenceExchange{InvocationId: "module-evidence-acceptance", RequestId: "selection"},
		Caller: sysengcontracts.AuthenticatedCaller{
			PrincipalId: "module-agent", ProjectId: "project-module", Role: sysengcontracts.CallerRoleAgent,
		},
		SnapshotKey: "source-model",
	}
	selected := roundTripSelection(t, selectionCall, func(ctx context.Context, port contracts.RepositoryEvidencePort) {
		repositoryAdapter.RunWithSelectionResolver(ctx, port, nil, reader.ResolveSelection)
	})
	if selected == nil || selected.Scope == nil || selected.Blocker != nil || selected.Exchange != selectionCall.Exchange ||
		selected.Scope.SnapshotId != commit || selected.Scope.ProjectId != "project-module" {
		t.Fatalf("registered selection did not yield the actual immutable scope: %+v", selected)
	}

	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	sourceState := immutableGitTreeState(t, workspace.workTree)
	tests := []struct {
		name, directory, moduleRoot, modulePath string
	}{
		{"nearest nested module", "service/generated/future", "service", "example.invalid/service"},
		{"outer module", "tools/generated/future", ".", "example.invalid/outer"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exchange := contracts.EvidenceExchange{InvocationId: selectionCall.Exchange.InvocationId, RequestId: tc.directory}
			related := contracts.BoundModelSelection{Scope: *selected.Scope, ModelEntry: "model/entry.sysml"}
			request := contracts.RepositoryEvidenceCall{
				Scope: *selected.Scope, Exchange: &exchange, UseCaseId: "UC05",
				RelatedModel: &related, GoPackageDirectory: &tc.directory,
			}
			scratch := t.TempDir()
			witnessed := make(chan string, 1)
			result := exchangeGoModuleCall(t, request, func(ctx context.Context, call contracts.RepositoryEvidenceCall) (contracts.RepositoryEvidenceResult, error) {
				if !reflect.DeepEqual(call, request) {
					return contracts.RepositoryEvidenceResult{}, fmt.Errorf("provider did not observe the admitted request: %+v", call)
				}
				modulePath, err := readCommittedModuleWitness(ctx, reader, call.Scope, tc.moduleRoot, scratch, goTool)
				if err != nil {
					return contracts.RepositoryEvidenceResult{}, err
				}
				witnessed <- modulePath
				return contracts.RepositoryEvidenceResult{
					Scope: call.Scope, Exchange: call.Exchange,
					GoModule: &contracts.GoModuleObservation{
						PackageDirectory: *call.GoPackageDirectory, Status: contracts.GoModuleStatusResolved,
						Root: &tc.moduleRoot, ModulePath: &modulePath,
					},
				}, nil
			})
			select {
			case actual := <-witnessed:
				if actual != tc.modulePath {
					t.Fatalf("pinned Go read %q from Git, want %q", actual, tc.modulePath)
				}
			default:
				t.Fatalf("native observer did not resolve real committed manifest: %+v", result)
			}
			want := contracts.GoModuleObservation{
				PackageDirectory: tc.directory, Status: contracts.GoModuleStatusResolved,
				Root: &tc.moduleRoot, ModulePath: &tc.modulePath,
			}
			if result.Scope != request.Scope || result.Exchange == nil || *result.Exchange != exchange ||
				result.GraphGeneration != nil || len(result.Gaps) != 0 || !reflect.DeepEqual(result.GoModule, &want) {
				t.Fatalf("Repository Evidence port discarded the independently verified module. Got %+v, want %+v", result, want)
			}
		})
	}
	if after := immutableGitTreeState(t, workspace.workTree); !reflect.DeepEqual(after, sourceState) {
		t.Fatal("reading module evidence mutated the source repository")
	}
}

func readCommittedModuleWitness(ctx context.Context, reader *repositoryAdapter.ImmutableGitReader, scope contracts.EvidenceScope, root, scratch, tool string) (string, error) {
	manifest, err := reader.ReadFile(ctx, scope, filepath.ToSlash(filepath.Join(root, "go.mod")))
	if err != nil {
		return "", err
	}
	file := filepath.Join(scratch, "go.mod")
	if err := os.WriteFile(file, manifest, 0o600); err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, tool, "list", "-m", "-json", "-mod=readonly")
	cmd.Dir = scratch
	cmd.Env = []string{
		"PATH=" + filepath.Dir(tool), "GOENV=off", "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off", "GOSUMDB=off",
		"GOTELEMETRY=off", "GOCACHE=" + filepath.Join(scratch, "cache"), "GOMODCACHE=" + filepath.Join(scratch, "modules"),
	}
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("observe the actual committed module with pinned Go: %w", err)
	}
	var observed struct {
		Path  string
		GoMod string
		Main  bool
	}
	if err := json.Unmarshal(output, &observed); err != nil {
		return "", err
	}
	expected, err := filepath.EvalSymlinks(file)
	if err != nil {
		return "", err
	}
	actual, err := filepath.EvalSymlinks(observed.GoMod)
	if err != nil || !observed.Main || observed.Path == "" || actual != expected {
		return "", fmt.Errorf("Go did not observe the exact committed main module: %+v, %v", observed, err)
	}
	return observed.Path, nil
}

func exchangeGoModuleCall(t *testing.T, request contracts.RepositoryEvidenceCall, observe repositoryObserver) contracts.RepositoryEvidenceResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	requests := make(chan contracts.RepositoryEvidenceCall)
	replies := make(chan contracts.RepositoryEvidenceResult)
	done := make(chan struct{})
	go func() {
		defer close(done)
		repositoryAdapter.Run(ctx, contracts.RepositoryEvidencePort{Request: requests, Result: replies}, observe)
	}()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("repository evidence endpoint did not stop")
		}
	}()
	select {
	case requests <- request:
	case <-ctx.Done():
		t.Fatalf("send module evidence request: %v", ctx.Err())
	}
	select {
	case result := <-replies:
		return result
	case <-ctx.Done():
		t.Fatalf("receive module evidence response: %v", ctx.Err())
		return contracts.RepositoryEvidenceResult{}
	}
}
