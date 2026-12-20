//go:build darwin && arm64

package verification_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	syseng "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const (
	nativeContractGit    = "/opt/homebrew/bin/git"
	nativeContractSysML  = "/opt/homebrew/bin/sysml"
	nativeContractModule = "example.invalid/source-proof"
	nativeContractEntry  = "model/client.sysml"
)

func TestUC05GoOwnerConsumesUnchangedNativeProviderEvidence(t *testing.T) {
	for _, test := range []struct{ modelOperator, goOperator string }{{"and", "&&"}, {"or", "||"}} {
		t.Run(test.modelOperator, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			snapshot, reader, tool, selection := committedNativeContractFixture(t, ctx, test.modelOperator)
			staged := invokeNativeContractOwner(t, ctx, snapshot, reader, tool, selection)
			reply := uc05Reply(t, staged)
			expected := []struct{ Path, Contents string }{
				{
					Path:     "Client/Use.go",
					Contents: "package client\n\nimport \"example.invalid/source-proof/Logic\"\n\nfunc Use(left bool, right bool) bool {\n\treturn logic.Ready(left, right)\n}\n",
				},
				{
					Path:     "Logic/Ready.go",
					Contents: fmt.Sprintf("package logic\n\nfunc Ready(left bool, right bool) bool {\n\treturn left %s right\n}\n", test.goOperator),
				},
			}
			if reply.Incomplete || len(reply.Blockers) != 0 || len(reply.AffectedParts) != 0 ||
				len(reply.UnresolvedDependencies) != 0 || len(reply.RemainingImplementation) != 0 || len(reply.Files) != len(expected) {
				t.Fatalf("native provider receipt did not reach two complete Go files: %+v", reply)
			}
			compileRoot := t.TempDir()
			for i, file := range reply.Files {
				if file.Path != expected[i].Path || file.Contents != expected[i].Contents {
					t.Fatalf("native Go file %d = %+v, want %+v", i, file, expected[i])
				}
				writeNativeContractFixture(t, compileRoot, file.Path, file.Contents)
			}
			compileNativeContractTruthTable(t, compileRoot, tool.Executable, test.goOperator)
		})
	}
}

func committedNativeContractFixture(t *testing.T, ctx context.Context, operator string) (string, *repositoryadapter.ImmutableGitReader, repositoryadapter.GoModuleTool, broker.BoundModelSelection) {
	t.Helper()
	workspace, snapshot := t.TempDir(), t.TempDir()
	nativeContractGitAt(t, workspace, "init", "-q", "--initial-branch=main")
	nativeContractGitAt(t, workspace, "config", "user.name", "UC05 native contract")
	nativeContractGitAt(t, workspace, "config", "user.email", "uc05-contract@example.invalid")
	files := map[string]string{
		"go.mod": "module " + nativeContractModule + "\n\ngo 1.27\n",
		nativeContractEntry: `package Client {
    private import ScalarValues::Boolean;
    private import Logic::Ready;
    calc def Use {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = Ready(left, right);
    }
}`,
		"model/logic.sysml": fmt.Sprintf(`package Logic {
    private import ScalarValues::Boolean;
    calc def Ready {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = left %s right;
    }
}`, operator),
		"model/decoy.sysml": `package Decoy {
    private import ScalarValues::Boolean;
    calc def Ready {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = false;
    }
}`,
	}
	for name, contents := range files {
		writeNativeContractFixture(t, workspace, name, contents)
	}
	nativeContractGitAt(t, workspace, "add", "--all")
	nativeContractGitAt(t, workspace, "commit", "-qm", "native source fixture")
	commit := nativeContractGitAt(t, workspace, "rev-parse", "HEAD")
	reader, err := repositoryadapter.NewImmutableGitReader(nativeContractGit, []repositoryadapter.GitSnapshotRegistration{{
		ProjectID: "native-contract", SelectionKey: "contract-fixture", GitDir: filepath.Join(workspace, ".git"), CommitID: commit,
	}})
	if err != nil {
		t.Fatal(err)
	}
	scope, err := reader.ResolveSelection(ctx, broker.RepositorySelectionResolutionCall{
		Caller: nativeContractCaller(), SnapshotKey: "contract-fixture",
		Exchange: broker.EvidenceExchange{InvocationId: "native-contract", RequestId: "select"},
	})
	if err != nil || scope.SnapshotId != commit {
		t.Fatalf("registered native snapshot: %+v %v", scope, err)
	}
	for name, expected := range files {
		if !strings.HasSuffix(name, ".sysml") {
			continue
		}
		source, err := reader.ReadFile(ctx, scope, name)
		if err != nil || string(source) != expected {
			t.Fatalf("native committed source %s: %v", name, err)
		}
		writeNativeContractFixture(t, snapshot, name, string(source))
	}
	executable, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	toolBytes, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	tool := repositoryadapter.GoModuleTool{
		Executable: executable, SHA256: fmt.Sprintf("%x", sha256.Sum256(toolBytes)), ScratchRoot: t.TempDir(),
	}
	return snapshot, reader, tool, broker.BoundModelSelection{Scope: scope, ModelEntry: nativeContractEntry}
}

func invokeNativeContractOwner(t *testing.T, ctx context.Context, snapshot string, reader *repositoryadapter.ImmutableGitReader,
	tool repositoryadapter.GoModuleTool, selection broker.BoundModelSelection) *broker.StagedWorkflowResult {
	t.Helper()
	modelRequests, modelResults := make(chan broker.ModelEvidenceCall, 1), make(chan broker.ModelEvidenceResult, 1)
	modelDone := make(chan error, 1)
	go func() {
		adapter := modeladapter.Adapter{SysML: nativeContractSysML, Scope: selection.Scope, SnapshotRoot: snapshot}
		modelDone <- adapter.Run(ctx, broker.ModelEvidencePort{Request: modelRequests, Result: modelResults})
	}()
	repoRequests, repoResults := make(chan broker.RepositoryEvidenceCall, 1), make(chan broker.RepositoryEvidenceResult, 1)
	go repositoryadapter.Run(ctx, broker.RepositoryEvidencePort{Request: repoRequests, Result: repoResults}, func(ctx context.Context, call broker.RepositoryEvidenceCall) (broker.RepositoryEvidenceResult, error) {
		return reader.ObserveGoModule(ctx, call, tool)
	})

	ports := newUC05OwnerPorts()
	dispatch := uc05Dispatch("native-contract", "Go", selection, &selection.Scope)
	dispatch.Caller = nativeContractCaller()
	dispatch.Request = syseng.GenerateSource{
		TargetLanguage: "Go", Model: syseng.ModelSelection{SnapshotKey: "contract-fixture", ModelEntry: selection.ModelEntry},
	}
	ports.dispatch <- dispatch
	owner := startUC05Owner(ctx, ports, &uc05ExchangeAllocator{invocationID: dispatch.InvocationId})

	request := uc05Receive(t, ports.modelRequests)
	modelRequests <- *request
	sourceFacts := uc05Receive(t, modelResults)
	if sourceFacts.Blocker != nil || sourceFacts.SourceGeneration == nil || sourceFacts.Exchange == nil ||
		*sourceFacts.Exchange != *request.Exchange || sourceFacts.SourceGeneration.Selection != selection {
		t.Fatalf("real ModelAdapter did not supply the bound fixture evidence: %+v", sourceFacts)
	}
	ports.modelEvidence <- &sourceFacts
	for {
		select {
		case request := <-ports.repositoryRequest:
			repoRequests <- *request
			observed := uc05Receive(t, repoResults)
			if observed.GoModule == nil || observed.GoModule.ModulePath == nil || *observed.GoModule.ModulePath != nativeContractModule {
				t.Fatalf("real RepositoryAdapter did not supply the selected Go module: %+v", observed)
			}
			ports.repositoryEvidence <- &observed
		case err := <-owner:
			if err != nil {
				t.Fatalf("Go source owner failed on real provider evidence: %v", err)
			}
			return uc05Receive(t, ports.staged)
		case err := <-modelDone:
			t.Fatalf("ModelAdapter stopped during the native fixture: %v", err)
		case <-ctx.Done():
			t.Fatalf("native provider composition: %v", ctx.Err())
		}
	}
}

func nativeContractCaller() syseng.AuthenticatedCaller {
	return syseng.AuthenticatedCaller{PrincipalId: "native-contract-agent", ProjectId: "native-contract", Role: syseng.CallerRoleAgent}
}

func nativeContractGitAt(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(nativeContractGit, append([]string{"--no-optional-locks"}, args...)...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/opt/homebrew/bin:/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0"}
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native Git fixture %v: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

func writeNativeContractFixture(t *testing.T, root, relative, contents string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func compileNativeContractTruthTable(t *testing.T, root, executable, operator string) {
	t.Helper()
	writeNativeContractFixture(t, root, "go.mod", "module "+nativeContractModule+"\n\ngo 1.27\n")
	writeNativeContractFixture(t, root, "acceptance_test.go", fmt.Sprintf(`package proof
import (
    "testing"

    client "example.invalid/source-proof/Client"
)
func TestGeneratedBehavior(t *testing.T) {
    values := []bool{false, true}
    for _, left := range values {
        for _, right := range values {
            if got, want := client.Use(left, right), left %s right; got != want {
                t.Fatalf("Use(%%t, %%t) = %%t, want %%t", left, right, got, want)
            }
        }
    }
}
`, operator))
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "test", "-count=1", "-v", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOENV=off", "GOFLAGS=", "GOPROXY=off", "GOSUMDB=off", "GOTOOLCHAIN=local")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the emitted Go failed the independent truth table: %v\n%s", err, output)
	}
	t.Logf("compiled emitted Go and verified the truth table:\n%s", output)
}
