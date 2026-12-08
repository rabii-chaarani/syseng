package modeladapter_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestInspectSourceGenerationProjectsResolvedImport(t *testing.T) {
	sysml := "/opt/homebrew/bin/sysml"
	if _, err := exec.LookPath(sysml); err != nil {
		t.Fatalf("find pinned OpenSysML CLI %s: %v", sysml, err)
	}

	for _, test := range []struct {
		name     string
		operator string
	}{
		{name: "and", operator: "and"},
		{name: "or", operator: "or"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := writeEvidenceFixture(t, uc05SourceGenerationFiles(test.operator))
			scope := contracts.EvidenceScope{
				ProjectId:  "uc05-native-source-facts",
				SnapshotId: uc05SourceGenerationSnapshotID(t, root),
			}
			const entry = "model/client.sysml"
			selectionExchange := contracts.EvidenceExchange{InvocationId: "uc05-source-facts", RequestId: "selection"}
			loadExchange := contracts.EvidenceExchange{InvocationId: "uc05-source-facts", RequestId: "load"}
			inspectExchange := contracts.EvidenceExchange{InvocationId: "uc05-source-facts", RequestId: "inspect"}
			selectionRequests := make(chan *contracts.ModelSelectionResolutionCall)
			selectionResults := make(chan *contracts.ModelSelectionResolutionResult)
			requests := make(chan contracts.ModelEvidenceCall)
			results := make(chan contracts.ModelEvidenceResult)
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			done := make(chan error, 1)
			go func() {
				done <- (modeladapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root}).Run(ctx, contracts.ModelEvidencePort{
					ResolveSelection: selectionRequests, ResolvedSelection: selectionResults, Request: requests, Result: results,
				})
			}()
			defer func() {
				cancel()
				select {
				case <-done:
				case <-time.After(2 * time.Second):
					t.Error("model adapter did not stop after cancellation")
				}
			}()

			selectionCall := &contracts.ModelSelectionResolutionCall{
				Exchange:    selectionExchange,
				Caller:      identity.AuthenticatedCaller{PrincipalId: "source-facts-test", ProjectId: scope.ProjectId, Role: identity.CallerRoleEngineer},
				SnapshotKey: scope.SnapshotId,
				ModelEntry:  entry,
			}
			select {
			case selectionRequests <- selectionCall:
			case <-ctx.Done():
				t.Fatalf("send bound model selection: %v", ctx.Err())
			}
			var selected *contracts.ModelSelectionResolutionResult
			select {
			case selected = <-selectionResults:
			case <-ctx.Done():
				t.Fatalf("receive bound model selection: %v", ctx.Err())
			}
			if selected == nil || selected.Exchange != selectionExchange || selected.Blocker != nil || selected.Bound == nil {
				t.Fatalf("fixture selection did not bind: %+v", selected)
			}
			wantSelection := contracts.BoundModelSelection{Scope: scope, ModelEntry: entry}
			if *selected.Bound != wantSelection {
				t.Fatalf("bound selection = %+v, want %+v", *selected.Bound, wantSelection)
			}

			loaded := exchange(t, ctx, requests, results, contracts.ModelEvidenceCall{
				Scope: scope, ModelEntry: selected.Bound.ModelEntry, Operation: contracts.ModelEvidenceOperationLoad, Exchange: &loadExchange,
			})
			if loaded.Scope != scope || loaded.Blocker != nil || loaded.Resolved == nil || len(loaded.Resolved.RootNamespaces) == 0 {
				t.Fatalf("native OpenSysML load did not succeed before source inspection: blocker=%v resolved=%+v", loaded.Blocker, loaded.Resolved)
			}
			if loaded.Exchange == nil || *loaded.Exchange != loadExchange || loaded.Exchange == &loadExchange {
				t.Fatalf("load did not echo an independent exchange copy: %+v", loaded.Exchange)
			}

			inspected := exchange(t, ctx, requests, results, contracts.ModelEvidenceCall{
				Scope: scope, ModelEntry: selected.Bound.ModelEntry,
				Operation: contracts.ModelEvidenceOperationInspectSourceGeneration, Exchange: &inspectExchange,
			})
			if inspected.Scope != scope || inspected.Exchange == nil || *inspected.Exchange != inspectExchange || inspected.Exchange == &inspectExchange {
				t.Fatalf("source inspection did not retain its exact scope and independent exchange: %+v", inspected)
			}
			if inspected.SourceGeneration == nil {
				reason := "<none>"
				if inspected.Blocker != nil {
					reason = *inspected.Blocker
				}
				t.Fatalf("native inspectSourceGeneration returned no typed receipt: blocker=%q", reason)
			}
			if inspected.Blocker != nil || inspected.SourceGenerationReadFailure != nil {
				t.Fatalf("successful source inspection returned a refusal: blocker=%v readFailure=%+v", inspected.Blocker, inspected.SourceGenerationReadFailure)
			}
			assertUC05SourceGenerationProjection(t, *inspected.SourceGeneration, wantSelection, test.operator)
			if got := uc05SourceGenerationSnapshotID(t, root); got != scope.SnapshotId {
				t.Fatalf("native inspection changed the immutable fixture: snapshot %s became %s", scope.SnapshotId, got)
			}
		})
	}
}

func uc05SourceGenerationFiles(operator string) map[string]string {
	return map[string]string{
		"model/client.sysml": `package Client {
    private import ScalarValues::Boolean;
    private import Logic::Ready;
    calc def Use {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = Ready(left, right);
    }
}
`,
		"model/logic.sysml": fmt.Sprintf(`package Logic {
    private import ScalarValues::Boolean;
    calc def Ready {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = left %s right;
    }
}
`, operator),
		"model/decoy.sysml": `package Decoy {
    private import ScalarValues::Boolean;
    calc def Ready {
        in attribute left : Boolean;
        in attribute right : Boolean;
        return attribute result : Boolean = left or right;
    }
}
`,
	}
}

func uc05SourceGenerationSnapshotID(t *testing.T, root string) string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sysml" {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	hash := sha256.New()
	for _, file := range files {
		relative, err := filepath.Rel(root, file)
		if err != nil {
			t.Fatal(err)
		}
		contents, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = hash.Write([]byte(filepath.ToSlash(relative)))
		_, _ = hash.Write([]byte{0})
		_, _ = hash.Write(contents)
		_, _ = hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func assertUC05SourceGenerationProjection(t *testing.T, receipt contracts.SourceGenerationReceipt, selection contracts.BoundModelSelection, operator string) {
	t.Helper()
	if receipt.Selection != selection {
		t.Fatalf("receipt selection = %+v, want %+v", receipt.Selection, selection)
	}
	if len(receipt.Units) != 2 {
		t.Fatalf("reached source unit count = %d, want only Client::Use and Logic::Ready", len(receipt.Units))
	}
	if count := uc05SourceGenerationDeclarations(receipt, "Decoy::Ready"); count != 0 {
		t.Fatalf("unimported same-name Decoy::Ready leaked into source facts (%d declarations)", count)
	}

	logic := uc05SourceGenerationDeclaration(t, receipt, "Logic::Ready")
	if len(logic.Inputs) != 2 {
		t.Fatalf("Logic::Ready input count = %d, want 2", len(logic.Inputs))
	}
	for i, name := range []string{"left", "right"} {
		input := logic.Inputs[i]
		if input.Name != name || input.TypeIdentity != "ScalarValues::Boolean" ||
			input.Lower != 1 || input.Upper == nil || *input.Upper != 1 || input.IsOrdered || !input.IsUnique {
			t.Fatalf("Logic::Ready input %d = %+v, want ordered signature position %q with Boolean [1..1], not ordered, unique", i, input, name)
		}
	}
	if logic.Body == nil || logic.Body.Form != contracts.SourceExpressionFormModelOperator ||
		logic.Body.TypeIdentity != "ScalarValues::Boolean" || logic.Body.Value == nil || *logic.Body.Value != operator {
		t.Fatalf("Logic::Ready body = %+v, want Boolean %s operator", logic.Body, operator)
	}
	if len(logic.Body.Operands) != 2 {
		t.Fatalf("%s operand count = %d, want ordered left and right references", operator, len(logic.Body.Operands))
	}
	for i, name := range []string{"left", "right"} {
		operand := logic.Body.Operands[i]
		want := "Logic::Ready::" + name
		if operand.Form != contracts.SourceExpressionFormQualifiedReference || operand.TypeIdentity != "ScalarValues::Boolean" ||
			operand.Value == nil || *operand.Value != want {
			t.Fatalf("%s operand %d = %+v, want resolved %s reference", operator, i, operand, want)
		}
	}

	client := uc05SourceGenerationDeclaration(t, receipt, "Client::Use")
	if !slices.Contains(client.RequiredDefinitions, "Logic::Ready") || slices.Contains(client.RequiredDefinitions, "Decoy::Ready") {
		t.Fatalf("Client::Use resolved dependencies = %v, want Logic::Ready and no Decoy::Ready", client.RequiredDefinitions)
	}
}

func uc05SourceGenerationDeclarations(receipt contracts.SourceGenerationReceipt, qualifiedName string) int {
	count := 0
	for _, unit := range receipt.Units {
		for _, declaration := range unit.Declarations {
			if declaration.QualifiedName == qualifiedName {
				count++
			}
		}
	}
	return count
}

func uc05SourceGenerationDeclaration(t *testing.T, receipt contracts.SourceGenerationReceipt, qualifiedName string) contracts.SourceDeclaration {
	t.Helper()
	var found contracts.SourceDeclaration
	count := 0
	for _, unit := range receipt.Units {
		for _, declaration := range unit.Declarations {
			if declaration.QualifiedName == qualifiedName {
				found = declaration
				count++
			}
		}
	}
	if count != 1 {
		t.Fatalf("expected one %s declaration, found %d in %+v", qualifiedName, count, receipt.Units)
	}
	return found
}
