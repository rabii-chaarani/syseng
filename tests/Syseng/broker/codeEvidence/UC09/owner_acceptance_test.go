package verification_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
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
