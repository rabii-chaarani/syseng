package verification_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestMilestone5UC09TraceOwnerBindsResolvedScopeAndReturnsExactCounterparts(t *testing.T) {
	const invocationID = "uc09-trace-owner-1"
	modelScope := brokercontracts.EvidenceScope{ProjectId: "project-7", SnapshotId: "model-immutable-4"}
	repositoryScope := brokercontracts.EvidenceScope{ProjectId: "project-7", SnapshotId: "repository-immutable-8"}
	graphGeneration := "graph-generation-3"
	graph := brokercontracts.TraceRepositoryGraphSelection{Generation: &graphGeneration}
	boundModel := brokercontracts.BoundModelSelection{Scope: modelScope, ModelEntry: "model/main.sysml"}
	caller := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "engineer-2",
		ProjectId:   "project-7",
		Role:        sysengcontracts.CallerRoleEngineer,
	}
	request := sysengcontracts.TraceCorrespondences{
		Model:        sysengcontracts.ModelSelection{SnapshotKey: "submitted-model-alias", ModelEntry: "model/alias.sysml"},
		Repository:   sysengcontracts.SnapshotSelection{SnapshotKey: "submitted-repository-alias"},
		EndpointKind: brokercontracts.EndpointKindActionEndpoint,
		Selection:    "SaveRecord",
	}
	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId:            invocationID,
		Caller:                  caller,
		Request:                 request,
		ModelEvidenceSelection:  &boundModel,
		RepositoryEvidenceScope: &repositoryScope,
		TraceRepositoryGraph:    &graph,
	}

	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	modelRequests := make(chan *brokercontracts.ModelEvidenceCall, 1)
	modelEvidence := make(chan *brokercontracts.ModelEvidenceResult, 1)
	repositoryRequests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	repositoryEvidence := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
	port := brokercontracts.WorkflowDispatchPort{
		Dispatch:           dispatches,
		Staged:             staged,
		ModelRequest:       modelRequests,
		ModelEvidence:      modelEvidence,
		RepositoryRequest:  repositoryRequests,
		RepositoryEvidence: repositoryEvidence,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ownerDone := make(chan error, 1)
	go func() { ownerDone <- codeevidence.RunTraceOwner(ctx, port) }()
	dispatches <- dispatch
	close(dispatches)

	var modelCall *brokercontracts.ModelEvidenceCall
	select {
	case modelCall = <-modelRequests:
	case err := <-ownerDone:
		t.Fatalf("trace owner returned before resolving the selected action: %v", err)
	case <-ctx.Done():
		t.Fatalf("trace owner did not request action evidence: %v", ctx.Err())
	}
	wantBinding := brokercontracts.TraceEvidenceBinding{
		Model:        boundModel,
		Repository:   repositoryScope,
		Graph:        graph,
		EndpointKind: brokercontracts.EndpointKindActionEndpoint,
		SelectionKey: "SaveRecord",
	}
	if modelCall.Operation != brokercontracts.ModelEvidenceOperationResolveTraceAction ||
		modelCall.Scope != modelScope || modelCall.ModelEntry != boundModel.ModelEntry ||
		modelCall.TraceSelection == nil || !reflect.DeepEqual(*modelCall.TraceSelection, wantBinding) {
		t.Fatalf("model trace request = %#v, want the canonical entry and exact admitted trace binding %#v", modelCall, wantBinding)
	}
	modelExchange := &brokercontracts.EvidenceExchange{InvocationId: invocationID, RequestId: "model-request-1"}
	modelCall.Exchange = modelExchange
	selectedAction := "action:catalog::SaveRecord"
	modelLookup := brokercontracts.TraceEndpointLookupResult{
		PinnedSelection:        wantBinding,
		EstablishedEndpointIds: []string{selectedAction},
		Complete:               true,
		UniqueEndpointId:       &selectedAction,
	}
	modelEvidence <- &brokercontracts.ModelEvidenceResult{
		Scope:          modelScope,
		Exchange:       modelExchange,
		TraceSelection: &modelLookup,
	}

	var repositoryCall *brokercontracts.RepositoryEvidenceCall
	select {
	case repositoryCall = <-repositoryRequests:
	case err := <-ownerDone:
		t.Fatalf("trace owner returned before collecting repository links: %v", err)
	case <-ctx.Done():
		t.Fatalf("trace owner did not request repository links: %v", ctx.Err())
	}
	wantLinkCall := brokercontracts.TraceRepositoryLinkCall{PinnedSelection: wantBinding, EndpointId: selectedAction}
	if repositoryCall.UseCaseId != "UC09" || repositoryCall.Scope != repositoryScope ||
		repositoryCall.TraceLinks == nil || !reflect.DeepEqual(*repositoryCall.TraceLinks, wantLinkCall) ||
		repositoryCall.TraceSelection != nil {
		t.Fatalf("repository trace request = %#v, want the exact resolved endpoint and generation-bound scope", repositoryCall)
	}
	repositoryExchange := &brokercontracts.EvidenceExchange{InvocationId: invocationID, RequestId: "repository-request-1"}
	repositoryCall.Exchange = repositoryExchange
	links := brokercontracts.TraceRepositoryLinkResult{
		ForEndpoint: wantLinkCall,
		Links: []brokercontracts.TraceLinkCandidate{
			{FunctionId: "function:catalog::SaveRecord", ActionId: selectedAction},
			{FunctionId: "function:catalog::SaveAudit", ActionId: selectedAction},
		},
	}
	repositoryEvidence <- &brokercontracts.RepositoryEvidenceResult{
		Scope:           repositoryScope,
		Exchange:        repositoryExchange,
		GraphGeneration: &graphGeneration,
		TraceLinks:      &links,
	}

	var result *brokercontracts.StagedWorkflowResult
	select {
	case result = <-staged:
	case err := <-ownerDone:
		t.Fatalf("trace owner returned before staging its reply: %v", err)
	case <-ctx.Done():
		t.Fatalf("trace owner did not stage a reply: %v", ctx.Err())
	}
	reply, ok := result.Reply.(sysengcontracts.CorrespondenceReply)
	if !ok {
		t.Fatalf("staged trace reply has type %T, want CorrespondenceReply", result.Reply)
	}
	wantCounterparts := []string{"function:catalog::SaveRecord", "function:catalog::SaveAudit"}
	if !reflect.DeepEqual([]string(reply.Counterparts), wantCounterparts) || reply.ClarificationFor != nil ||
		reply.TraceGapFor != nil || reply.OutsideScopeFor != nil {
		t.Fatalf("trace reply = %#v, want exactly the supported counterparts %v", reply, wantCounterparts)
	}
	select {
	case err := <-ownerDone:
		if err != nil {
			t.Fatalf("trace owner returned after staging the reply: %v", err)
		}
	case <-ctx.Done():
		t.Fatalf("trace owner did not finish after one invocation: %v", ctx.Err())
	}
}

func TestMilestone5UC09ModelAdapterTraceOperationsRequireEnrollment(t *testing.T) {
	scope := brokercontracts.EvidenceScope{ProjectId: "project-7", SnapshotId: "model-immutable-4"}
	repositoryScope := brokercontracts.EvidenceScope{ProjectId: "project-7", SnapshotId: "repository-immutable-8"}
	graphGeneration := "graph-generation-3"
	modelBinding := brokercontracts.TraceEvidenceBinding{
		Model:        brokercontracts.BoundModelSelection{Scope: scope, ModelEntry: "model/entry.sysml"},
		Repository:   repositoryScope,
		Graph:        brokercontracts.TraceRepositoryGraphSelection{Generation: &graphGeneration},
		EndpointKind: brokercontracts.EndpointKindActionEndpoint,
		SelectionKey: "Save",
	}
	root := writeUC09TraceFixture(t, map[string]string{
		"model/entry.sysml": "package First { action def Save; } package Second { action def Save; }",
	})
	sysml, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatalf("find standalone OpenSysML CLI: %v", err)
	}

	resolveCall := brokercontracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: modelBinding.Model.ModelEntry,
		Operation: brokercontracts.ModelEvidenceOperationResolveTraceAction,
		Exchange:  &brokercontracts.EvidenceExchange{InvocationId: "trace-model-1", RequestId: "resolve-1"},
		TraceSelection: &modelBinding,
	}
	actions := brokercontracts.TraceActionVerificationCall{
		ForEndpoint: brokercontracts.TraceRepositoryLinkCall{
			PinnedSelection: brokercontracts.TraceEvidenceBinding{
				Model: modelBinding.Model, Repository: modelBinding.Repository, Graph: modelBinding.Graph,
				EndpointKind: brokercontracts.EndpointKindFunctionEndpoint, SelectionKey: "Save",
			},
			EndpointId: "function:save",
		},
		ProposedActionIds: []string{"First::Save", "Second::Save", "Missing::Save"},
	}
	verifyCall := brokercontracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: modelBinding.Model.ModelEntry,
		Operation: brokercontracts.ModelEvidenceOperationVerifyTraceActions,
		Exchange:  &brokercontracts.EvidenceExchange{InvocationId: "trace-model-1", RequestId: "verify-1"},
		TraceActions: &actions,
	}

	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "")
	for _, call := range []brokercontracts.ModelEvidenceCall{resolveCall, verifyCall} {
		result := runUC09ModelAdapterCall(t, sysml, root, scope, call)
		if result.Blocker == nil || result.TraceSelection != nil || result.TraceActions != nil {
			t.Fatalf("standalone trace adapter ran without enrollment: %+v", result)
		}
	}

	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	resolved := runUC09ModelAdapterCall(t, sysml, root, scope, resolveCall)
	if resolved.Blocker != nil || resolved.TraceSelection == nil || !resolved.TraceSelection.Complete ||
		!reflect.DeepEqual([]string(resolved.TraceSelection.EstablishedEndpointIds), []string{"First::Save", "Second::Save"}) ||
		resolved.TraceSelection.UniqueEndpointId != nil || !reflect.DeepEqual(resolved.TraceSelection.PinnedSelection, modelBinding) {
		t.Fatalf("model action lookup did not report the exact same-name endpoints: %+v", resolved)
	}
	verified := runUC09ModelAdapterCall(t, sysml, root, scope, verifyCall)
	if verified.Blocker != nil || verified.TraceActions == nil ||
		!reflect.DeepEqual(verified.TraceActions.ForActions, actions) ||
		!reflect.DeepEqual([]string(verified.TraceActions.VerifiedActionIds), []string{"First::Save", "Second::Save"}) {
		t.Fatalf("model action verification did not return its exact supported subset: %+v", verified)
	}
}

func writeUC09TraceFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, contents := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func runUC09ModelAdapterCall(t *testing.T, sysml, root string, scope brokercontracts.EvidenceScope, call brokercontracts.ModelEvidenceCall) brokercontracts.ModelEvidenceResult {
	t.Helper()
	requests := make(chan brokercontracts.ModelEvidenceCall)
	results := make(chan brokercontracts.ModelEvidenceResult)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- (modeladapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root}).Run(ctx, brokercontracts.ModelEvidencePort{Request: requests, Result: results})
	}()
	select {
	case requests <- call:
	case <-ctx.Done():
		t.Fatalf("model adapter did not accept UC09 request: %v", ctx.Err())
	}
	close(requests)
	var result brokercontracts.ModelEvidenceResult
	select {
	case result = <-results:
	case err := <-done:
		t.Fatalf("model adapter returned before its UC09 response: %v", err)
	case <-ctx.Done():
		t.Fatalf("model adapter did not return its UC09 response: %v", ctx.Err())
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("model adapter returned an error: %v", err)
		}
	case <-ctx.Done():
		t.Fatalf("model adapter did not stop after one request: %v", ctx.Err())
	}
	return result
}
