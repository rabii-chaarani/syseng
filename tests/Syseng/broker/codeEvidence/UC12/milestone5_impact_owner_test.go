package verification_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type milestone5ImpactDeltaProvider func(context.Context, codeevidence.ImpactDeltaRequest) (codeevidence.ImpactDeltaReceipt, error)

func (provider milestone5ImpactDeltaProvider) ResolveImpactDelta(ctx context.Context, request codeevidence.ImpactDeltaRequest) (codeevidence.ImpactDeltaReceipt, error) {
	return provider(ctx, request)
}

func TestMilestone5UC12OwnerAppliesQualifiedProposedDeltaWithSupportingPaths(t *testing.T) {
	dispatch := milestone5ImpactDispatch("inv-proposal", "head-r1", modelvalue.List[string]{"A"})
	request := dispatch.Request.(contracts.AssessChangeImpact)
	description := "proposed relation A to C"
	request.Change = &description
	dispatch.Request = request
	scope := *dispatch.RepositoryEvidenceScope
	generation := "graph-head-r1"
	dependencies := brokercontracts.RepositoryEvidence{
		Elements: modelvalue.List[string]{"A", "B", "C", "D"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{
			milestone5Relation("ab", "A", "B"),
			milestone5Relation("bc", "B", "C"),
			milestone5Relation("cd", "C", "D"),
		},
	}

	provider := milestone5ImpactDeltaProvider(func(_ context.Context, input codeevidence.ImpactDeltaRequest) (codeevidence.ImpactDeltaReceipt, error) {
		if input.InvocationId != dispatch.InvocationId || input.Scope != scope || input.GraphGeneration != generation ||
			!reflect.DeepEqual(input.Call, request) || !reflect.DeepEqual(input.Repository, dependencies) {
			t.Fatalf("delta provider request is not bound to the admitted pinned call: %+v", input)
		}
		if input.Exchange.InvocationId != dispatch.InvocationId || input.Exchange.RequestId == "" {
			t.Fatalf("delta provider request lacks a fresh invocation exchange: %+v", input.Exchange)
		}
		return milestone5ImpactReceipt(input, codeevidence.ImpactDeltaKindProposed, codecontracts.SubmittedChange{
			Targets:    modelvalue.List[string]{"A"},
			Superseded: modelvalue.List[string]{"bc"},
			Relations:  modelvalue.List[brokercontracts.ImpactRelation]{milestone5Relation("ac", "A", "C")},
		}), nil
	})

	call, reply := runMilestone5ImpactOwner(t, dispatch, dependencies, generation, provider)
	if call.UseCaseId != "UC12" || call.Scope != scope || !slices.Equal(call.Selection, request.Targets) || call.RelatedModel != nil {
		t.Fatalf("owner did not use the pinned UC12 repository evidence call: %+v", call)
	}
	if reply.ModelType() != "SysengChangeInterfaces::ChangeImpactReply" {
		t.Fatalf("owner returned a non-pinned reply type %q", reply.ModelType())
	}
	if !reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) || reply.Incomplete || len(reply.UnresolvedTargets) != 0 || len(reply.UnresolvedRelations) != 0 {
		t.Fatalf("qualified proposed change reply = %+v", reply)
	}
	want := modelvalue.List[codecontracts.ImpactPath]{
		{Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"}},
		{Effect: "C", Nodes: modelvalue.Nonempty[string]{"A", "C"}, RelationIds: modelvalue.List[string]{"ac"}},
		{Effect: "D", Nodes: modelvalue.Nonempty[string]{"A", "C", "D"}, RelationIds: modelvalue.List[string]{"ac", "cd"}},
	}
	if !reflect.DeepEqual(reply.Downstream, want) {
		t.Fatalf("proposed downstream paths = %+v, want %+v", reply.Downstream, want)
	}
}

func TestMilestone5UC12OwnerAppliesCompletedDeltaOnlyForBoundBaseAndHead(t *testing.T) {
	dispatch := milestone5ImpactDispatch("inv-completed", "head-r2", modelvalue.List[string]{"A"})
	request := dispatch.Request.(contracts.AssessChangeImpact)
	description := "completed relation removal"
	request.Change = &description
	dispatch.Request = request
	scope := *dispatch.RepositoryEvidenceScope
	generation := "graph-head-r2"
	baseScope := brokercontracts.EvidenceScope{ProjectId: scope.ProjectId, SnapshotId: "base-r1"}
	baseGeneration := "graph-base-r1"
	dependencies := brokercontracts.RepositoryEvidence{
		Elements: modelvalue.List[string]{"A", "B", "C", "D"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{
			milestone5Relation("bc", "B", "C"),
			milestone5Relation("cd", "C", "D"),
		},
	}

	provider := milestone5ImpactDeltaProvider(func(_ context.Context, input codeevidence.ImpactDeltaRequest) (codeevidence.ImpactDeltaReceipt, error) {
		receipt := milestone5ImpactReceipt(input, codeevidence.ImpactDeltaKindCompleted, codecontracts.SubmittedChange{
			Targets:    modelvalue.List[string]{"A", "B"},
			Superseded: modelvalue.List[string]{"ab"},
		})
		receipt.BaseScope = &baseScope
		receipt.BaseGraphGeneration = &baseGeneration
		return receipt, nil
	})

	_, reply := runMilestone5ImpactOwner(t, dispatch, dependencies, generation, provider)
	wantPaths := modelvalue.List[codecontracts.ImpactPath]{
		{Effect: "C", Nodes: modelvalue.Nonempty[string]{"B", "C"}, RelationIds: modelvalue.List[string]{"bc"}},
		{Effect: "D", Nodes: modelvalue.Nonempty[string]{"B", "C", "D"}, RelationIds: modelvalue.List[string]{"bc", "cd"}},
	}
	if !reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A", "B"}) || !reflect.DeepEqual(reply.Downstream, wantPaths) || reply.Incomplete || len(reply.UnresolvedTargets) != 0 || len(reply.UnresolvedRelations) != 0 {
		t.Fatalf("completed delta reply = %+v, want direct A/B and paths from B through the current head", reply)
	}
}

func TestMilestone5UC12OwnerStagesPartialWhenOnlyChangeEvidenceIsMissing(t *testing.T) {
	dispatch := milestone5ImpactDispatch("inv-change-evidence-gap", "head-r1", modelvalue.List[string]{"A"})
	dependencies := brokercontracts.RepositoryEvidence{
		Elements:  modelvalue.List[string]{"A", "B"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{milestone5Relation("ab", "A", "B")},
	}
	_, reply := runMilestone5ImpactOwner(t, dispatch, dependencies, "graph-head-r1", nil)
	wantPaths := modelvalue.List[codecontracts.ImpactPath]{
		{Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"}},
	}
	if !reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) || !reflect.DeepEqual(reply.Downstream, wantPaths) ||
		len(reply.UnresolvedTargets) != 0 || !reflect.DeepEqual(reply.UnresolvedRelations, modelvalue.List[string]{"change delta evidence unavailable"}) || !reply.Incomplete {
		t.Fatalf("owner did not stage the trace with its unresolved change evidence: %+v", reply)
	}
}

func TestMilestone5UC12OwnerKeepsSupportedImpactsAndFreshClarification(t *testing.T) {
	first := milestone5ImpactDispatch("inv-original", "head-original", modelvalue.List[string]{"A", "missing-target"})
	firstDependencies := brokercontracts.RepositoryEvidence{
		Elements: modelvalue.List[string]{"A", "B", "C"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{
			milestone5Relation("ab", "A", "B"),
			milestone5Relation("bc", "B", "C"),
			{Identity: "unknown-from-B", Origin: "B"},
		},
	}
	_, partial := runMilestone5ImpactOwner(t, first, firstDependencies, "graph-original", nil)
	if !reflect.DeepEqual(partial.Direct, modelvalue.List[string]{"A"}) || !reflect.DeepEqual(partial.UnresolvedTargets, modelvalue.List[string]{"missing-target"}) ||
		!containsMilestone5String(partial.UnresolvedRelations, "unknown-from-B") ||
		!containsMilestone5String(partial.UnresolvedRelations, "change delta evidence unavailable") || !partial.Incomplete {
		t.Fatalf("partial evidence did not identify the unsupported scope while retaining direct impact: %+v", partial)
	}
	wantPartialPaths := modelvalue.List[codecontracts.ImpactPath]{
		{Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"}},
		{Effect: "C", Nodes: modelvalue.Nonempty[string]{"A", "B", "C"}, RelationIds: modelvalue.List[string]{"ab", "bc"}},
	}
	if !reflect.DeepEqual(partial.Downstream, wantPartialPaths) {
		t.Fatalf("partial reply discarded or fabricated supported paths: %+v", partial.Downstream)
	}

	clarified := milestone5ImpactDispatch("inv-clarified", "head-clarified", modelvalue.List[string]{"X"})
	clarifiedScope := *clarified.RepositoryEvidenceScope
	clarifiedGeneration := "graph-clarified"
	provider := milestone5ImpactDeltaProvider(func(_ context.Context, input codeevidence.ImpactDeltaRequest) (codeevidence.ImpactDeltaReceipt, error) {
		if input.Scope != clarifiedScope || input.GraphGeneration != clarifiedGeneration || input.InvocationId != clarified.InvocationId {
			t.Fatalf("clarification reused stale impact evidence: %+v", input)
		}
		return milestone5ImpactReceipt(input, codeevidence.ImpactDeltaKindProposed, codecontracts.SubmittedChange{
			Targets: modelvalue.List[string]{"X"},
		}), nil
	})
	_, complete := runMilestone5ImpactOwner(t, clarified, brokercontracts.RepositoryEvidence{
		Elements:  modelvalue.List[string]{"X", "Y"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{milestone5Relation("xy", "X", "Y")},
	}, clarifiedGeneration, provider)
	if !reflect.DeepEqual(complete.Direct, modelvalue.List[string]{"X"}) ||
		!reflect.DeepEqual(complete.Downstream, modelvalue.List[codecontracts.ImpactPath]{{Effect: "Y", Nodes: modelvalue.Nonempty[string]{"X", "Y"}, RelationIds: modelvalue.List[string]{"xy"}}}) ||
		complete.Incomplete || len(complete.UnresolvedTargets) != 0 || len(complete.UnresolvedRelations) != 0 {
		t.Fatalf("fresh clarification did not replace the earlier partial assessment: %+v", complete)
	}
}

func TestMilestone5UC12OwnerRejectsUnboundDeltaReceipt(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*codeevidence.ImpactDeltaReceipt)
	}{
		{name: "wrong exchange", mutate: func(receipt *codeevidence.ImpactDeltaReceipt) { receipt.Exchange.RequestId = "replayed" }},
		{name: "wrong head scope", mutate: func(receipt *codeevidence.ImpactDeltaReceipt) { receipt.Scope.SnapshotId = "other-head" }},
		{name: "wrong graph generation", mutate: func(receipt *codeevidence.ImpactDeltaReceipt) { receipt.GraphGeneration = "stale-generation" }},
		{name: "wrong base project", mutate: func(receipt *codeevidence.ImpactDeltaReceipt) {
			receipt.Kind = codeevidence.ImpactDeltaKindCompleted
			receipt.BaseScope = &brokercontracts.EvidenceScope{ProjectId: "other-project", SnapshotId: "base-r1"}
			generation := "base-generation"
			receipt.BaseGraphGeneration = &generation
		}},
		{name: "missing base generation", mutate: func(receipt *codeevidence.ImpactDeltaReceipt) {
			receipt.Kind = codeevidence.ImpactDeltaKindCompleted
			receipt.BaseScope = &brokercontracts.EvidenceScope{ProjectId: receipt.Scope.ProjectId, SnapshotId: "base-r1"}
			receipt.BaseGraphGeneration = nil
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dispatch := milestone5ImpactDispatch("inv-unbound", "head-r1", modelvalue.List[string]{"A"})
			scope := *dispatch.RepositoryEvidenceScope
			generation := "graph-head-r1"
			provider := milestone5ImpactDeltaProvider(func(_ context.Context, input codeevidence.ImpactDeltaRequest) (codeevidence.ImpactDeltaReceipt, error) {
				receipt := milestone5ImpactReceipt(input, codeevidence.ImpactDeltaKindProposed, codecontracts.SubmittedChange{
					Targets:           modelvalue.List[string]{"A"},
					EvidencedElements: modelvalue.List[string]{"X"},
					Relations:         modelvalue.List[brokercontracts.ImpactRelation]{milestone5Relation("ax", "A", "X")},
				})
				test.mutate(&receipt)
				return receipt, nil
			})
			_, reply := runMilestone5ImpactOwner(t, dispatch, brokercontracts.RepositoryEvidence{
				Elements:  modelvalue.List[string]{"A", "B"},
				Relations: modelvalue.List[brokercontracts.ImpactRelation]{milestone5Relation("ab", "A", "B")},
			}, generation, provider)
			if !reply.Incomplete || !containsMilestone5String(reply.UnresolvedRelations, "change delta evidence unavailable") {
				t.Fatalf("unbound delta receipt did not leave a named evidence gap: %+v", reply)
			}
			if !reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) ||
				!reflect.DeepEqual(reply.Downstream, modelvalue.List[codecontracts.ImpactPath]{{Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"}}}) {
				t.Fatalf("unbound delta evidence replaced supported repository impacts for %s: %+v", scope.SnapshotId, reply)
			}
			for _, path := range reply.Downstream {
				if path.Effect == "X" || slices.Contains(path.Nodes, "X") {
					t.Fatalf("unbound delta was used as an impact witness: %+v", path)
				}
			}
		})
	}
}

func TestMilestone5UC12OwnerRejectsRepositoryEvidenceOutsideAdmittedSnapshot(t *testing.T) {
	dispatch := milestone5ImpactDispatch("inv-repository-mismatch", "head-r1", modelvalue.List[string]{"A"})
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	responses := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- codeevidence.RunImpactOwner(ctx, brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses,
		})
	}()
	call := <-requests
	if call == nil {
		t.Fatal("UC12 owner sent no repository evidence request")
	}
	call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-mismatch"}
	exchange := *call.Exchange
	generation := "graph-other-head"
	responses <- &brokercontracts.RepositoryEvidenceResult{
		Scope:    brokercontracts.EvidenceScope{ProjectId: call.Scope.ProjectId, SnapshotId: "other-head"},
		Exchange: &exchange, GraphGeneration: &generation,
		Dependencies: &brokercontracts.RepositoryEvidence{Elements: modelvalue.List[string]{"A", "X"}, Relations: modelvalue.List[brokercontracts.ImpactRelation]{milestone5Relation("ax", "A", "X")}},
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("owner accepted repository evidence from another snapshot")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if len(staged) != 0 {
		t.Fatalf("owner staged impact from another snapshot: %+v", <-staged)
	}
}

func TestMilestone5UC12OwnerRejectsRepositoryEvidenceWithMismatchedExchange(t *testing.T) {
	dispatch := milestone5ImpactDispatch("inv-repository-exchange-mismatch", "head-r1", modelvalue.List[string]{"A"})
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	responses := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- codeevidence.RunImpactOwner(ctx, brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses,
		})
	}()
	call := <-requests
	if call == nil {
		t.Fatal("UC12 owner sent no repository evidence request")
	}
	call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-assigned"}
	responseExchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-replayed"}
	generation := "graph-head-r1"
	responses <- &brokercontracts.RepositoryEvidenceResult{
		Scope: call.Scope, Exchange: &responseExchange, GraphGeneration: &generation,
		Dependencies: &brokercontracts.RepositoryEvidence{Elements: modelvalue.List[string]{"A"}},
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("owner accepted repository evidence with another exchange")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if len(staged) != 0 {
		t.Fatalf("owner staged impact from another repository exchange: %+v", <-staged)
	}
}

func TestMilestone5UC12OwnerCancellationDoesNotStageReply(t *testing.T) {
	dispatch := milestone5ImpactDispatch("inv-canceled", "head-r1", modelvalue.List[string]{"A"})
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	responses := make(chan *brokercontracts.RepositoryEvidenceResult)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- codeevidence.RunImpactOwner(ctx, brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses,
		})
	}()
	select {
	case call := <-requests:
		if call == nil {
			t.Fatal("UC12 owner sent a nil repository evidence request")
		}
		cancel()
	case err := <-done:
		t.Fatalf("UC12 owner returned before waiting for repository evidence: %v", err)
	case <-time.After(3 * time.Second):
		t.Fatal("UC12 owner did not request repository evidence")
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("UC12 owner error = %v, want context cancellation", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("UC12 owner did not stop after cancellation")
	}
	if len(staged) != 0 {
		t.Fatalf("UC12 owner staged a reply after cancellation: %+v", <-staged)
	}
}

func TestMilestone5UC12OwnerReportsUnavailableRepositoryEvidenceAsPartial(t *testing.T) {
	dispatch := milestone5ImpactDispatch("inv-repository-unavailable", "head-r1", modelvalue.List[string]{"A"})
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	responses := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- codeevidence.RunImpactOwner(ctx, brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses,
		})
	}()
	call := <-requests
	if call == nil {
		t.Fatal("UC12 owner sent no repository evidence request")
	}
	call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-unavailable"}
	exchange := *call.Exchange
	responses <- &brokercontracts.RepositoryEvidenceResult{Scope: call.Scope, Exchange: &exchange, Gaps: modelvalue.List[string]{"graph generation unavailable"}}
	result := <-staged
	if result == nil {
		t.Fatal("UC12 owner staged no partial result for unavailable repository evidence")
	}
	if err := <-done; err != nil {
		t.Fatalf("UC12 owner returned an error for unavailable evidence: %v", err)
	}
	reply, ok := result.Reply.(contracts.ChangeImpactReply)
	if !ok {
		t.Fatalf("UC12 partial reply has type %T", result.Reply)
	}
	if !reply.Incomplete || len(reply.Direct) != 0 || !reflect.DeepEqual(reply.UnresolvedTargets, modelvalue.List[string]{"A"}) ||
		!containsMilestone5String(reply.UnresolvedRelations, "repository dependency evidence unavailable") ||
		!containsMilestone5String(reply.UnresolvedRelations, "change delta evidence unavailable") {
		t.Fatalf("unavailable repository evidence was not surfaced as a partial gap: %+v", reply)
	}
}

func runMilestone5ImpactOwner(t *testing.T, dispatch brokercontracts.WorkflowDispatch, dependencies brokercontracts.RepositoryEvidence, generation string, provider codeevidence.ImpactDeltaProvider) (brokercontracts.RepositoryEvidenceCall, contracts.ChangeImpactReply) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	responses := make(chan *brokercontracts.RepositoryEvidenceResult, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult, 1)
	port := brokercontracts.WorkflowDispatchPort{Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses}
	done := make(chan error, 1)
	go func() {
		if provider == nil {
			done <- codeevidence.RunImpactOwner(ctx, port)
			return
		}
		done <- codeevidence.RunImpactOwnerWithDeltaProvider(ctx, port, provider)
	}()

	var call brokercontracts.RepositoryEvidenceCall
	select {
	case received, ok := <-requests:
		if !ok || received == nil {
			t.Fatal("UC12 owner did not request repository evidence")
		}
		call = *received
		if call.Scope.ProjectId == "" || call.Scope.SnapshotId == "" || call.UseCaseId != "UC12" {
			t.Fatalf("UC12 repository evidence request lost the admitted scope: %+v", call)
		}
		call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "repository-" + dispatch.InvocationId}
		received.Exchange = call.Exchange
		exchange := *call.Exchange
		responses <- &brokercontracts.RepositoryEvidenceResult{
			Scope: call.Scope, Exchange: &exchange, GraphGeneration: &generation, Dependencies: &dependencies,
		}
	case err := <-done:
		t.Fatalf("owner exited before requesting repository evidence: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}

	var result *brokercontracts.StagedWorkflowResult
	select {
	case result = <-staged:
		if result == nil {
			t.Fatal("UC12 owner staged a nil result")
		}
	case err := <-done:
		t.Fatalf("UC12 owner returned before staging its assessment: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := <-done; err != nil {
		t.Fatalf("UC12 owner failed after staging its assessment: %v", err)
	}
	reply, ok := result.Reply.(contracts.ChangeImpactReply)
	if !ok {
		t.Fatalf("UC12 owner staged reply %T, want pinned ChangeImpactReply", result.Reply)
	}
	return call, reply
}

func milestone5ImpactDispatch(invocationID, snapshotID string, targets modelvalue.List[string]) brokercontracts.WorkflowDispatch {
	return brokercontracts.WorkflowDispatch{
		InvocationId: invocationID,
		Caller:       contracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: "project-1", Role: contracts.CallerRoleAgent},
		Request: contracts.AssessChangeImpact{
			Repository: contracts.SnapshotSelection{SnapshotKey: snapshotID},
			Targets:    targets,
		},
		RepositoryEvidenceScope: &brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: snapshotID},
	}
}

func milestone5ImpactReceipt(request codeevidence.ImpactDeltaRequest, kind codeevidence.ImpactDeltaKind, change codecontracts.SubmittedChange) codeevidence.ImpactDeltaReceipt {
	return codeevidence.ImpactDeltaReceipt{
		Exchange: request.Exchange, Kind: kind, Scope: request.Scope,
		GraphGeneration: request.GraphGeneration, Change: change,
	}
}

func milestone5Relation(identity, origin, affected string) brokercontracts.ImpactRelation {
	return brokercontracts.ImpactRelation{Identity: identity, Origin: origin, Affected: &affected}
}

func containsMilestone5String(values modelvalue.List[string], expected string) bool {
	return slices.Contains(values, expected)
}

func TestMilestone5UC12PreservesSubmittedEvidence(t *testing.T) {
	dispatch := milestone5ImpactDispatch("pinned", "head", []string{"A"})
	dependencies := brokercontracts.RepositoryEvidence{Elements: []string{"A", "B", "C"}, Relations: []brokercontracts.ImpactRelation{milestone5Relation("ab", "A", "B")}}
	provider := milestone5ImpactDeltaProvider(func(_ context.Context, input codeevidence.ImpactDeltaRequest) (codeevidence.ImpactDeltaReceipt, error) {
		input.Call.Targets[0] = "C"
		*input.Repository.Relations[0].Affected = "C"
		return milestone5ImpactReceipt(input, codeevidence.ImpactDeltaKindProposed, codecontracts.SubmittedChange{}), nil
	})
	_, got := runMilestone5ImpactOwner(t, dispatch, dependencies, "g", provider)
	if !slices.Equal(got.Direct, []string{"A"}) || len(got.Downstream) != 1 || got.Downstream[0].Effect != "B" || *dependencies.Relations[0].Affected != "B" {
		t.Fatalf("provider changed submitted evidence %+v", got)
	}
}

func TestMilestone5UC12ConflictingProposal(t *testing.T) {
	dispatch := milestone5ImpactDispatch("conflict", "head", []string{"A"})
	dependencies := brokercontracts.RepositoryEvidence{Elements: []string{"A", "B", "C"}}
	provider := milestone5ImpactDeltaProvider(func(_ context.Context, input codeevidence.ImpactDeltaRequest) (codeevidence.ImpactDeltaReceipt, error) {
		return milestone5ImpactReceipt(input, codeevidence.ImpactDeltaKindProposed, codecontracts.SubmittedChange{Relations: []brokercontracts.ImpactRelation{milestone5Relation("collision", "A", "B"), milestone5Relation("collision", "A", "C")}}), nil
	})
	_, got := runMilestone5ImpactOwner(t, dispatch, dependencies, "g", provider)
	if !got.Incomplete || len(got.Downstream) != 0 || len(got.UnresolvedRelations) == 0 {
		t.Fatalf("published a conflicting path %+v", got)
	}
}
