package verification_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	artifactgeneration "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const uc05ModulePath = "example.test/project"

type uc05OwnerPorts struct {
	port               brokercontracts.WorkflowDispatchPort
	dispatch           chan brokercontracts.WorkflowDispatch
	modelRequests      chan *brokercontracts.ModelEvidenceCall
	modelEvidence      chan *brokercontracts.ModelEvidenceResult
	repositoryRequest  chan *brokercontracts.RepositoryEvidenceCall
	repositoryEvidence chan *brokercontracts.RepositoryEvidenceResult
	staged             chan *brokercontracts.StagedWorkflowResult
}

func newUC05OwnerPorts() uc05OwnerPorts {
	dispatch := make(chan brokercontracts.WorkflowDispatch, 1)
	modelRequests := make(chan *brokercontracts.ModelEvidenceCall, 1)
	modelEvidence := make(chan *brokercontracts.ModelEvidenceResult, 1)
	repositoryRequest := make(chan *brokercontracts.RepositoryEvidenceCall, 2)
	repositoryEvidence := make(chan *brokercontracts.RepositoryEvidenceResult, 2)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	return uc05OwnerPorts{
		port: brokercontracts.WorkflowDispatchPort{
			Dispatch:           dispatch,
			ModelRequest:       modelRequests,
			ModelEvidence:      modelEvidence,
			RepositoryRequest:  repositoryRequest,
			RepositoryEvidence: repositoryEvidence,
			Staged:             staged,
		},
		dispatch:           dispatch,
		modelRequests:      modelRequests,
		modelEvidence:      modelEvidence,
		repositoryRequest:  repositoryRequest,
		repositoryEvidence: repositoryEvidence,
		staged:             staged,
	}
}

type uc05ExchangeAllocator struct {
	invocationID string
	issued       []brokercontracts.EvidenceExchange
}

func (a *uc05ExchangeAllocator) allocate() (brokercontracts.EvidenceExchange, error) {
	exchange := brokercontracts.EvidenceExchange{
		InvocationId: a.invocationID,
		RequestId:    fmt.Sprintf("trusted-request-%d", len(a.issued)+1),
	}
	a.issued = append(a.issued, exchange)
	return exchange, nil
}

func uc05Dispatch(invocationID, targetLanguage string, bound brokercontracts.BoundModelSelection, repository *brokercontracts.EvidenceScope) brokercontracts.WorkflowDispatch {
	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId: invocationID,
		Request: sysengcontracts.GenerateSource{
			Model:          sysengcontracts.ModelSelection{SnapshotKey: "caller-snapshot", ModelEntry: "caller-entry"},
			TargetLanguage: targetLanguage,
		},
		ModelEvidenceSelection:  &bound,
		RepositoryEvidenceScope: repository,
	}
	dispatch.Caller.PrincipalId = "agent-1"
	dispatch.Caller.ProjectId = bound.Scope.ProjectId
	dispatch.Caller.Role = "agent"
	return dispatch
}

func uc05BoundSelection() brokercontracts.BoundModelSelection {
	return brokercontracts.BoundModelSelection{
		Scope:      brokercontracts.EvidenceScope{ProjectId: "project-7", SnapshotId: "snapshot-42"},
		ModelEntry: "SysengModel::Syseng",
	}
}

func uc05Receive[T any](t *testing.T, channel <-chan T) T {
	t.Helper()
	select {
	case value, ok := <-channel:
		if !ok {
			t.Fatal("owner exchange channel closed")
		}
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for UC05 owner exchange")
		var zero T
		return zero
	}
}

func startUC05Owner(ctx context.Context, ports uc05OwnerPorts, allocator *uc05ExchangeAllocator) <-chan error {
	done := make(chan error, 1)
	go func() {
		done <- artifactgeneration.RunSourceGenerationOwner(ctx, ports.port, allocator.allocate)
	}()
	return done
}

func uc05AssertModelRequest(t *testing.T, got *brokercontracts.ModelEvidenceCall, bound brokercontracts.BoundModelSelection, exchange brokercontracts.EvidenceExchange) {
	t.Helper()
	if got == nil || got.Scope != bound.Scope || got.ModelEntry != bound.ModelEntry || got.Operation != brokercontracts.ModelEvidenceOperationInspectSourceGeneration {
		t.Fatalf("model request = %#v, want bound source-generation inspection", got)
	}
	if got.Exchange == nil || *got.Exchange != exchange || len(got.Draft) != 0 || got.Scenario != nil || got.FeatureSelection != nil {
		t.Fatalf("model request authority = %#v, want exchange %#v and no unrelated payload", got, exchange)
	}
}

func uc05ModelResult(bound brokercontracts.BoundModelSelection, exchange brokercontracts.EvidenceExchange, units ...brokercontracts.SourceGenerationUnit) *brokercontracts.ModelEvidenceResult {
	receipt := &brokercontracts.SourceGenerationReceipt{Selection: bound, Units: units}
	return &brokercontracts.ModelEvidenceResult{Scope: bound.Scope, Exchange: &exchange, SourceGeneration: receipt}
}

func uc05BooleanParameter(name string) brokercontracts.SourceParameter {
	one := int64(1)
	return brokercontracts.SourceParameter{
		Name: name, TypeIdentity: "ScalarValues::Boolean", Lower: 1, Upper: &one, IsOrdered: true, IsUnique: true,
	}
}

func uc05Reference(value string) brokercontracts.SourceExpression {
	return brokercontracts.SourceExpression{
		Form: brokercontracts.SourceExpressionFormQualifiedReference, Value: &value,
		TypeIdentity: "ScalarValues::Boolean",
	}
}

func uc05LogicUnit(operator string) brokercontracts.SourceGenerationUnit {
	operatorValue := operator
	return brokercontracts.SourceGenerationUnit{
		QualifiedName:    "SysengModel::Logic::Gate",
		OwningNamespaces: modelvalue.List[string]{"Logic"},
		Declarations: modelvalue.List[brokercontracts.SourceDeclaration]{
			{
				QualifiedName: "SysengModel::Logic::Gate::Ready",
				Kind:          "ActionDefinition",
				Inputs: modelvalue.List[brokercontracts.SourceParameter]{
					uc05BooleanParameter("left"), uc05BooleanParameter("right"),
				},
				Outputs: modelvalue.List[brokercontracts.SourceParameter]{uc05BooleanParameter("result")},
				Body: &brokercontracts.SourceExpression{
					Form: brokercontracts.SourceExpressionFormModelOperator, Value: &operatorValue,
					TypeIdentity: "ScalarValues::Boolean",
					Operands: modelvalue.List[brokercontracts.SourceExpression]{
						uc05Reference("SysengModel::Logic::Gate::left"),
						uc05Reference("SysengModel::Logic::Gate::right"),
					},
				},
			},
		},
	}
}

func uc05ClientUnit() brokercontracts.SourceGenerationUnit {
	call := "SysengModel::Logic::Gate::Ready"
	return brokercontracts.SourceGenerationUnit{
		QualifiedName:    "SysengModel::Client::Use",
		OwningNamespaces: modelvalue.List[string]{"Client"},
		Declarations: modelvalue.List[brokercontracts.SourceDeclaration]{
			{
				QualifiedName: "SysengModel::Client::Use::Run",
				Kind:          "ActionDefinition",
				Inputs: modelvalue.List[brokercontracts.SourceParameter]{
					uc05BooleanParameter("left"), uc05BooleanParameter("right"),
				},
				Outputs: modelvalue.List[brokercontracts.SourceParameter]{uc05BooleanParameter("result")},
				Body: &brokercontracts.SourceExpression{
					Form: brokercontracts.SourceExpressionFormQualifiedReference, Value: &call,
					TypeIdentity: "ScalarValues::Boolean",
					Operands: modelvalue.List[brokercontracts.SourceExpression]{
						uc05Reference("SysengModel::Client::Use::left"),
						uc05Reference("SysengModel::Client::Use::right"),
					},
				},
				RequiredDefinitions: modelvalue.List[string]{call},
			},
		},
	}
}

func uc05ModuleResult(scope brokercontracts.EvidenceScope, exchange brokercontracts.EvidenceExchange, packageDirectory string) *brokercontracts.RepositoryEvidenceResult {
	root, modulePath := ".", uc05ModulePath
	module := &brokercontracts.GoModuleObservation{
		PackageDirectory: packageDirectory,
		Status:           brokercontracts.GoModuleStatusResolved,
		Root:             &root,
		ModulePath:       &modulePath,
	}
	return &brokercontracts.RepositoryEvidenceResult{Scope: scope, Exchange: &exchange, GoModule: module}
}

func uc05Reply(t *testing.T, staged *brokercontracts.StagedWorkflowResult) sysengcontracts.SourceGenerationReply {
	t.Helper()
	if staged == nil || len(staged.Effects) != 0 {
		t.Fatalf("staged result = %#v, want source reply without an agent publication proposal", staged)
	}
	return uc05TypedReply(t, staged)
}

func uc05TypedReply(t *testing.T, staged *brokercontracts.StagedWorkflowResult) sysengcontracts.SourceGenerationReply {
	t.Helper()
	if staged == nil {
		t.Fatal("owner did not stage a reply")
	}
	switch reply := staged.Reply.(type) {
	case sysengcontracts.SourceGenerationReply:
		return reply
	case *sysengcontracts.SourceGenerationReply:
		if reply != nil {
			return *reply
		}
	}
	t.Fatalf("staged reply has type %T, want SourceGenerationReply", staged.Reply)
	return sysengcontracts.SourceGenerationReply{}
}

func uc05RunValidOwner(t *testing.T, invocationID, targetLanguage string, units []brokercontracts.SourceGenerationUnit, packageDirectories []string) (sysengcontracts.SourceGenerationReply, []brokercontracts.EvidenceExchange) {
	t.Helper()
	bound := uc05BoundSelection()
	var repositoryScope *brokercontracts.EvidenceScope
	if len(packageDirectories) > 0 {
		repositoryScope = &bound.Scope
	}
	dispatch := uc05Dispatch(invocationID, targetLanguage, bound, repositoryScope)
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: invocationID}
	done := startUC05Owner(context.Background(), ports, allocator)

	modelRequestExchange := brokercontracts.EvidenceExchange{InvocationId: invocationID, RequestId: "trusted-request-1"}
	uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, modelRequestExchange)
	ports.modelEvidence <- uc05ModelResult(bound, modelRequestExchange, units...)

	wantDirectories := make(map[string]bool, len(packageDirectories))
	for _, directory := range packageDirectories {
		wantDirectories[directory] = true
	}
	for range packageDirectories {
		request := uc05Receive(t, ports.repositoryRequest)
		if request == nil || request.UseCaseId != "UC05" || request.Scope != bound.Scope || request.RelatedModel == nil || *request.RelatedModel != bound || len(request.Selection) != 0 {
			t.Fatalf("repository request = %#v, want the bound UC05 Go module query", request)
		}
		if request.GoPackageDirectory == nil || !wantDirectories[*request.GoPackageDirectory] {
			t.Fatalf("repository package directory = %#v, want one of %v", request.GoPackageDirectory, packageDirectories)
		}
		directory := *request.GoPackageDirectory
		if !wantDirectories[directory] {
			t.Fatalf("duplicate Go module request for %q", directory)
		}
		delete(wantDirectories, directory)
		if request.Exchange == nil || request.Exchange.InvocationId != invocationID || request.Exchange.RequestId == "" || *request.Exchange == modelRequestExchange {
			t.Fatalf("repository exchange = %#v, want a distinct trusted exchange", request.Exchange)
		}
		ports.repositoryEvidence <- uc05ModuleResult(bound.Scope, *request.Exchange, directory)
	}
	if len(wantDirectories) != 0 {
		t.Fatalf("unqueried Go package directories: %v", wantDirectories)
	}

	if err := uc05Receive(t, done); err != nil {
		t.Fatalf("owner returned error: %v", err)
	}
	return uc05Reply(t, uc05Receive(t, ports.staged)), allocator.issued
}

func TestUC05SourceGenerationOwnerEmitsExactGoProgram(t *testing.T) {
	reply, exchanges := uc05RunValidOwner(t, "invocation-complete", "Go",
		[]brokercontracts.SourceGenerationUnit{uc05LogicUnit("and"), uc05ClientUnit()}, []string{"Client", "Logic"})
	wantFiles := modelvalue.List[brokercontracts.SourceFile]{
		{Path: "Client/Use.go", Contents: "package client\n\nimport \"example.test/project/Logic\"\n\nfunc Run(left bool, right bool) bool {\n\treturn logic.Ready(left, right)\n}\n"},
		{Path: "Logic/Gate.go", Contents: "package logic\n\nfunc Ready(left bool, right bool) bool {\n\treturn left && right\n}\n"},
	}
	wantPaths := modelvalue.List[string]{"Client/Use.go", "Logic/Gate.go"}
	language := "Go"
	if !reflect.DeepEqual(reply.Files, wantFiles) || !reflect.DeepEqual(reply.ReturnedFiles, wantPaths) || reply.ReplyLanguage == nil || *reply.ReplyLanguage != language || reply.Incomplete || len(reply.Blockers) != 0 {
		t.Fatalf("source reply = %#v, want exact Go files and complete result", reply)
	}
	if len(exchanges) != 3 || exchanges[0] == exchanges[1] || exchanges[0] == exchanges[2] || exchanges[1] == exchanges[2] {
		t.Fatalf("allocated exchanges = %#v, want distinct model and package observations", exchanges)
	}
	if got := uc05CompileAndRun(t, reply.Files); got != "false false false true\n" {
		t.Fatalf("generated Go behavior = %q, want AND truth table", got)
	}
}

func TestUC05SourceGenerationOwnerReportsVerifiedReadFailure(t *testing.T) {
	bound := uc05BoundSelection()
	bound.Scope.SnapshotId = "snapshot-unreadable"
	dispatch := uc05Dispatch("invocation-unreadable", "Go", bound, nil)
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
	done := startUC05Owner(context.Background(), ports, allocator)
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "trusted-request-1"}
	uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, exchange)
	ports.modelEvidence <- &brokercontracts.ModelEvidenceResult{
		Scope: bound.Scope, Exchange: &exchange,
		SourceGenerationReadFailure: &brokercontracts.ModelSelectionReadFailure{Scope: bound.Scope, Reason: "model cannot be read"},
	}
	if err := uc05Receive(t, done); err != nil {
		t.Fatalf("owner returned error for verified read failure: %v", err)
	}
	reply := uc05Reply(t, uc05Receive(t, ports.staged))
	if len(reply.Files) != 0 || !reflect.DeepEqual(reply.Blockers, modelvalue.List[string]{"unreadable model"}) {
		t.Fatalf("read failure reply = %#v, want no files and unreadable model blocker", reply)
	}
	if len(ports.repositoryRequest) != 0 {
		t.Fatal("owner queried a Go module for a rejected model")
	}

	corrected, _ := uc05RunValidOwner(t, "invocation-readable", "Go",
		[]brokercontracts.SourceGenerationUnit{uc05LogicUnit("or")}, nil)
	wantFiles := modelvalue.List[brokercontracts.SourceFile]{{
		Path:     "Logic/Gate.go",
		Contents: "package logic\n\nfunc Ready(left bool, right bool) bool {\n\treturn left || right\n}\n",
	}}
	if !reflect.DeepEqual(corrected.Files, wantFiles) || corrected.ReplyLanguage == nil ||
		*corrected.ReplyLanguage != "Go" || len(corrected.Blockers) != 0 {
		t.Fatalf("readable correction = %#v, want the exact Go files and language", corrected)
	}
}

func TestUC05SourceGenerationOwnerRejectsStaleEvidenceThenUsesFreshInvocation(t *testing.T) {
	bound := uc05BoundSelection()
	dispatch := uc05Dispatch("invocation-stale", "Go", bound, nil)
	ports := newUC05OwnerPorts()
	ports.dispatch <- dispatch
	allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
	done := startUC05Owner(context.Background(), ports, allocator)
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "trusted-request-1"}
	uc05AssertModelRequest(t, uc05Receive(t, ports.modelRequests), bound, exchange)
	stale := uc05ModelResult(bound, exchange, uc05LogicUnit("and"))
	stale.Scope.SnapshotId = "snapshot-old"
	ports.modelEvidence <- stale
	if err := uc05Receive(t, done); err == nil {
		t.Fatal("owner accepted model evidence from a stale snapshot")
	}
	select {
	case staged := <-ports.staged:
		t.Fatalf("owner staged stale source output: %#v", staged)
	default:
	}

	corrected, exchanges := uc05RunValidOwner(t, "invocation-corrected", "Go",
		[]brokercontracts.SourceGenerationUnit{uc05LogicUnit("and")}, nil)
	if len(corrected.Files) != 1 || corrected.Files[0].Path != "Logic/Gate.go" || len(exchanges) != 1 || exchanges[0].InvocationId != "invocation-corrected" || exchanges[0] == exchange {
		t.Fatalf("corrected invocation result = %#v, exchanges = %#v", corrected, exchanges)
	}
}

func uc05CompileAndRun(t *testing.T, files modelvalue.List[brokercontracts.SourceFile]) string {
	t.Helper()
	root := t.TempDir()
	write := func(path, contents string) {
		t.Helper()
		fullPath := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.test/project\n\ngo 1.27.4\n")
	for _, file := range files {
		write(file.Path, file.Contents)
	}
	write("main.go", "package main\n\nimport (\n\t\"fmt\"\n\t\"example.test/project/Client\"\n)\n\nfunc main() {\n\tfmt.Println(client.Run(false, false), client.Run(false, true), client.Run(true, false), client.Run(true, true))\n}\n")
	command := exec.Command("go", "run", ".")
	command.Dir = root
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go run generated source: %v\n%s", err, output)
	}
	return string(output)
}

func TestContractRequiresAdmittedSelection(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	for _, fault := range []string{"attempt", "snapshot", "entry", "repository"} {
		p := newUC05OwnerPorts()
		bound := uc05BoundSelection()
		d := uc05Dispatch("setup", "Go", bound, &bound.Scope)
		q := d.Request.(sysengcontracts.GenerateSource)
		q.Model = sysengcontracts.ModelSelection{SnapshotKey: bound.Scope.SnapshotId, ModelEntry: bound.ModelEntry}
		d.Attempt = &sysengcontracts.AgentAttempt{Caller: d.Caller}
		switch fault {
		case "attempt":
			d.Attempt = nil
		case "snapshot":
			q.Model.SnapshotKey = "unexpected"
		case "entry":
			q.Model.ModelEntry = "unexpected"
		case "repository":
			d.RepositoryEvidenceScope = nil
		}
		d.Request = q
		p.dispatch <- d
		allocator := uc05ExchangeAllocator{invocationID: d.InvocationId}
		p.modelEvidence <- uc05ModelResult(bound, brokercontracts.EvidenceExchange{InvocationId: d.InvocationId, RequestId: "trusted-request-1"})
		err := artifactgeneration.RunContractOwner(t.Context(), p.port, allocator.allocate)
		if err == nil || len(p.modelRequests) != 0 || len(p.staged) != 0 {
			t.Errorf("%s: unauthorized evidence access or reply, err %v", fault, err)
		}
	}
}

func TestContractRejectsOrdinaryEvidence(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", "1")
	p := newUC05OwnerPorts()
	bound := uc05BoundSelection()
	bound.ModelEntry = "model/entry.sysml"
	d := uc05Dispatch("admitted", "Go", bound, &bound.Scope)
	d.Request = sysengcontracts.GenerateSource{Model: sysengcontracts.ModelSelection{SnapshotKey: bound.Scope.SnapshotId, ModelEntry: bound.ModelEntry}, TargetLanguage: "Go"}
	d.Attempt = &sysengcontracts.AgentAttempt{Caller: d.Caller}
	p.dispatch <- d
	allocator := uc05ExchangeAllocator{invocationID: d.InvocationId}
	unit := brokercontracts.SourceGenerationUnit{
		QualifiedName: "Api::Ordinary", OwningNamespaces: []string{"Api"},
		Declarations: []brokercontracts.SourceDeclaration{{QualifiedName: "Api::Ordinary", Kind: "CalculationDefinition", Outputs: []brokercontracts.SourceParameter{uc05BooleanParameter("valid")}}},
	}
	p.modelEvidence <- uc05ModelResult(bound, brokercontracts.EvidenceExchange{InvocationId: d.InvocationId, RequestId: "trusted-request-1"}, unit)
	if err := artifactgeneration.RunContractOwner(t.Context(), p.port, allocator.allocate); err == nil || len(p.staged) != 0 {
		t.Fatal("ordinary bodyless source evidence admitted without contract inspection", err)
	}
}
