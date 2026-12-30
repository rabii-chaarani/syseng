package verification_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestRunImpactEvidenceOwnerAppliesQualifiedProposalThroughSnapshotEvidence(t *testing.T) {
	scope := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head-r1"}
	dispatch := brokercontracts.WorkflowDispatch{
		InvocationId:            "inv-proposal",
		Caller:                  contracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: scope.ProjectId, Role: contracts.CallerRoleAgent},
		RepositoryEvidenceScope: &scope,
		Request: contracts.AssessChangeImpactWithEvidenceCall{
			Repository: contracts.SnapshotSelection{SnapshotKey: scope.SnapshotId},
			Targets:    modelvalue.List[string]{"A"},
			Kind:       contracts.ImpactChangeKindProposed,
			Proposal: &contracts.ProposedImpactFacts{
				RemovedRelations: modelvalue.List[string]{"bc"},
				AddedRelations:   modelvalue.List[contracts.ProposedImpactRelation]{{Identity: "ac", Origin: "A", Affected: "C"}},
			},
		},
	}
	dependencies := brokercontracts.RepositoryEvidence{
		Elements: modelvalue.List[string]{"A", "B", "C", "D"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{
			impactEvidenceRelation("ab", "A", "B"),
			impactEvidenceRelation("bc", "B", "C"),
			impactEvidenceRelation("cd", "C", "D"),
		},
	}
	requests, reply, err := runImpactEvidenceOwnerTest(t, dispatch, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		if _, ok := call.Uc12.(brokercontracts.ReadImpactSnapshot); !ok {
			t.Fatalf("first UC12 evidence request = %T, want ReadImpactSnapshot", call.Uc12)
		}
		generation := "graph-head-r1"
		observation := brokercontracts.ImpactSnapshotObservation{}
		return &brokercontracts.RepositoryEvidenceResult{Scope: call.Scope, Exchange: call.Exchange, GraphGeneration: &generation, Dependencies: &dependencies, Uc12: observation}
	})
	if err != nil {
		t.Fatalf("UC12 evidence owner: %v", err)
	}
	if len(requests) != 1 || requests[0].UseCaseId != "UC12" || requests[0].Scope != scope || len(requests[0].Selection) != 1 || requests[0].Selection[0] != "A" {
		t.Fatalf("UC12 snapshot requests = %+v", requests)
	}
	if reply.ModelType() != "SysengUC12Interface::ChangeImpactEvidenceReply" || reply.Kind != contracts.ImpactChangeKindProposed || reply.Incomplete || reply.SnapshotId == nil || *reply.SnapshotId != scope.SnapshotId || reply.BaseSnapshotId != nil {
		t.Fatalf("typed impact reply = %+v", reply)
	}
	if reply.AppliedProposal == nil || !reflect.DeepEqual(*reply.AppliedProposal, *dispatch.Request.(contracts.AssessChangeImpactWithEvidenceCall).Proposal) {
		t.Fatalf("applied proposal = %+v", reply.AppliedProposal)
	}
	want := modelvalue.List[codecontracts.ImpactPath]{
		{Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"}},
		{Effect: "C", Nodes: modelvalue.Nonempty[string]{"A", "C"}, RelationIds: modelvalue.List[string]{"ac"}},
		{Effect: "D", Nodes: modelvalue.Nonempty[string]{"A", "C", "D"}, RelationIds: modelvalue.List[string]{"ac", "cd"}},
	}
	if !reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) || !reflect.DeepEqual(reply.Downstream, want) ||
		len(reply.UnresolvedTargets) != 0 || len(reply.UnresolvedRelations) != 0 || len(reply.UnresolvedChangeEvidence) != 0 {
		t.Fatalf("qualified proposal reply = %+v", reply)
	}
}

func TestRunImpactEvidenceOwnerReportsEvidenceOnlyPartialWithoutLosingHeadTrace(t *testing.T) {
	scope := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head-r1"}
	dispatch := impactEvidenceDispatch("inv-no-proposal", scope, contracts.AssessChangeImpactWithEvidenceCall{
		Repository: contracts.SnapshotSelection{SnapshotKey: "opaque-head-selection"},
		Targets:    modelvalue.List[string]{"A"},
		Kind:       contracts.ImpactChangeKindProposed,
	})
	dependencies := brokercontracts.RepositoryEvidence{Elements: modelvalue.List[string]{"A", "B"}, Relations: modelvalue.List[brokercontracts.ImpactRelation]{impactEvidenceRelation("ab", "A", "B")}}
	_, reply, err := runImpactEvidenceOwnerTest(t, dispatch, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		generation := "graph-head-r1"
		return impactSnapshotResponse(call, generation, dependencies)
	})
	if err != nil {
		t.Fatalf("UC12 evidence owner: %v", err)
	}
	if reply.SnapshotId == nil || *reply.SnapshotId != scope.SnapshotId || reply.AppliedProposal != nil || !reply.Incomplete ||
		!reflect.DeepEqual(reply.UnresolvedChangeEvidence, modelvalue.List[string]{"proposed dependency facts unavailable"}) ||
		!reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) ||
		!reflect.DeepEqual(reply.Downstream, modelvalue.List[codecontracts.ImpactPath]{{Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"}}}) {
		t.Fatalf("missing proposal did not preserve the verified head trace as partial: %+v", reply)
	}
}

func TestRunImpactEvidenceOwnerAcceptsEmptyCompletedDeltaWithOpaqueSelections(t *testing.T) {
	head := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "resolved-head"}
	dispatch := impactEvidenceDispatch("inv-empty-completed", head, contracts.AssessChangeImpactWithEvidenceCall{
		Repository:    contracts.SnapshotSelection{SnapshotKey: "head-selector"},
		Targets:       modelvalue.List[string]{"A"},
		Kind:          contracts.ImpactChangeKindCompleted,
		CompletedBase: &contracts.SnapshotSelection{SnapshotKey: "base-selector"},
	})
	dispatch.CompletedBaseScope = &head
	dependencies := brokercontracts.RepositoryEvidence{Elements: modelvalue.List[string]{"A", "B"}, Relations: modelvalue.List[brokercontracts.ImpactRelation]{impactEvidenceRelation("ab", "A", "B")}}
	requestCount := 0
	requests, reply, err := runImpactEvidenceOwnerTest(t, dispatch, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		requestCount++
		if requestCount == 1 {
			if _, ok := call.Uc12.(brokercontracts.ReadImpactSnapshot); !ok {
				t.Fatalf("request 1 payload = %T, want ReadImpactSnapshot", call.Uc12)
			}
			generation := "graph-resolved-head"
			return impactSnapshotResponse(call, generation, dependencies)
		}
		comparisonRequest, ok := call.Uc12.(brokercontracts.CompareCompletedImpactChange)
		if !ok || comparisonRequest.Base != head || call.Scope != head {
			t.Fatalf("request 2 payload/scope = %+v, want comparison against independently resolved head scope", call)
		}
		generation, baseGeneration := "graph-resolved-head", "graph-resolved-head"
		return &brokercontracts.RepositoryEvidenceResult{
			Scope: call.Scope, Exchange: call.Exchange, GraphGeneration: &generation,
			Uc12: brokercontracts.CompletedImpactComparison{Base: head, BaseGraphGeneration: &baseGeneration, Delta: &brokercontracts.ObservedImpactDelta{}},
		}
	})
	if err != nil {
		t.Fatalf("UC12 evidence owner: %v", err)
	}
	if requestCount != 2 || len(requests) != 2 || requests[0].Exchange == nil || requests[1].Exchange == nil || *requests[0].Exchange == *requests[1].Exchange {
		t.Fatalf("completed evidence did not use two fresh request exchanges: %+v", requests)
	}
	if reply.SnapshotId == nil || *reply.SnapshotId != head.SnapshotId || reply.BaseSnapshotId == nil || *reply.BaseSnapshotId != head.SnapshotId ||
		reply.Kind != contracts.ImpactChangeKindCompleted || reply.Incomplete || len(reply.UnresolvedChangeEvidence) != 0 ||
		!reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) || len(reply.Downstream) != 1 || reply.Downstream[0].Effect != "B" {
		t.Fatalf("valid empty completed comparison reply = %+v", reply)
	}
}

func TestRunImpactEvidenceOwnerRetainsDisputesWhenCompletedDeltaIsUnavailable(t *testing.T) {
	head := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head-r2"}
	base := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "base-r1"}
	dispatch := impactEvidenceDispatch("inv-gap-only-comparison", head, contracts.AssessChangeImpactWithEvidenceCall{
		Repository:    contracts.SnapshotSelection{SnapshotKey: "opaque-head"},
		Targets:       modelvalue.List[string]{"A"},
		Kind:          contracts.ImpactChangeKindCompleted,
		CompletedBase: &contracts.SnapshotSelection{SnapshotKey: "opaque-base"},
	})
	dispatch.CompletedBaseScope = &base
	dependencies := brokercontracts.RepositoryEvidence{Elements: modelvalue.List[string]{"A", "B"}, Relations: modelvalue.List[brokercontracts.ImpactRelation]{impactEvidenceRelation("ab", "A", "B")}}
	requestCount := 0
	_, reply, err := runImpactEvidenceOwnerTest(t, dispatch, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		requestCount++
		if requestCount == 1 {
			generation := "graph-head-r2"
			return impactSnapshotResponse(call, generation, dependencies)
		}
		if _, ok := call.Uc12.(brokercontracts.CompareCompletedImpactChange); !ok {
			t.Fatalf("request 2 payload = %T, want CompareCompletedImpactChange", call.Uc12)
		}
		return &brokercontracts.RepositoryEvidenceResult{
			Scope: call.Scope, Exchange: call.Exchange,
			Uc12: brokercontracts.CompletedImpactComparison{Base: base, DisputedRelations: modelvalue.List[string]{"ab"}},
		}
	})
	if err != nil {
		t.Fatalf("UC12 evidence owner: %v", err)
	}
	if reply.BaseSnapshotId != nil || !reply.Incomplete || !slices.Contains(reply.UnresolvedChangeEvidence, "completed change comparison unavailable") ||
		!slices.Contains(reply.UnresolvedChangeEvidence, "unresolved relation witness: ab") ||
		!reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) || len(reply.Downstream) != 0 {
		t.Fatalf("gap-only comparison did not withhold its disputed head edge: %+v", reply)
	}
}

func TestRunImpactEvidenceOwnerWithholdsEdgesIncidentToRemovedElements(t *testing.T) {
	head := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head-removed-element"}
	base := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "base-removed-element"}
	dispatch := impactEvidenceDispatch("inv-removed-element", head, contracts.AssessChangeImpactWithEvidenceCall{
		Repository:    contracts.SnapshotSelection{SnapshotKey: "head-selector"},
		Targets:       modelvalue.List[string]{"A"},
		Kind:          contracts.ImpactChangeKindCompleted,
		CompletedBase: &contracts.SnapshotSelection{SnapshotKey: "base-selector"},
	})
	dispatch.CompletedBaseScope = &base
	dependencies := brokercontracts.RepositoryEvidence{
		Elements: modelvalue.List[string]{"A", "X", "Y"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{
			impactEvidenceRelation("ax", "A", "X"), impactEvidenceRelation("xy", "X", "Y"),
		},
	}
	requestCount := 0
	_, reply, err := runImpactEvidenceOwnerTest(t, dispatch, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		requestCount++
		if requestCount == 1 {
			generation := "graph-head-removed-element"
			return impactSnapshotResponse(call, generation, dependencies)
		}
		generation, baseGeneration := "graph-head-removed-element", "graph-base-removed-element"
		return &brokercontracts.RepositoryEvidenceResult{
			Scope: call.Scope, Exchange: call.Exchange, GraphGeneration: &generation,
			Uc12: brokercontracts.CompletedImpactComparison{Base: base, BaseGraphGeneration: &baseGeneration,
				Delta: &brokercontracts.ObservedImpactDelta{RemovedElements: modelvalue.List[string]{"X"}}},
		}
	})
	if err != nil {
		t.Fatalf("UC12 evidence owner: %v", err)
	}
	if !reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A", "X"}) || len(reply.Downstream) != 0 || reply.Incomplete || len(reply.UnresolvedChangeEvidence) != 0 {
		t.Fatalf("removed-element edges survived in the completed impact report: %+v", reply)
	}
}

func TestRunImpactEvidenceOwnerReportsUnanchoredCompletedRelationRoot(t *testing.T) {
	head := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head-unanchored"}
	base := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "base-unanchored"}
	dispatch := impactEvidenceDispatch("inv-unanchored-root", head, contracts.AssessChangeImpactWithEvidenceCall{
		Repository:    contracts.SnapshotSelection{SnapshotKey: "head-selector"},
		Targets:       modelvalue.List[string]{"A"},
		Kind:          contracts.ImpactChangeKindCompleted,
		CompletedBase: &contracts.SnapshotSelection{SnapshotKey: "base-selector"},
	})
	dispatch.CompletedBaseScope = &base
	dependencies := brokercontracts.RepositoryEvidence{
		Elements: modelvalue.List[string]{"A", "B", "X", "Y"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{
			impactEvidenceRelation("ab", "A", "B"), impactEvidenceRelation("xy", "X", "Y"),
		},
	}
	requestCount := 0
	_, reply, err := runImpactEvidenceOwnerTest(t, dispatch, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		requestCount++
		if requestCount == 1 {
			generation := "graph-head-unanchored"
			return impactSnapshotResponse(call, generation, dependencies)
		}
		generation, baseGeneration := "graph-head-unanchored", "graph-base-unanchored"
		return &brokercontracts.RepositoryEvidenceResult{
			Scope: call.Scope, Exchange: call.Exchange, GraphGeneration: &generation,
			Uc12: brokercontracts.CompletedImpactComparison{Base: base, BaseGraphGeneration: &baseGeneration,
				Delta: &brokercontracts.ObservedImpactDelta{
					IntroducedRelations: modelvalue.List[brokercontracts.ImpactRelation]{impactEvidenceRelation("xy", "X", "Y")},
				}},
		}
	})
	if err != nil {
		t.Fatalf("UC12 evidence owner: %v", err)
	}
	if !reply.Incomplete || !slices.Contains(reply.UnresolvedChangeEvidence, "unresolved change root for introduced relation: xy") ||
		!reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) ||
		!reflect.DeepEqual(reply.Downstream, modelvalue.List[codecontracts.ImpactPath]{{Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"}}}) {
		t.Fatalf("unanchored completed relation was fabricated as impact: %+v", reply)
	}
}

func TestRunImpactEvidenceOwnerDoesNotUseStaleCompletedExchange(t *testing.T) {
	head := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head-stale-exchange"}
	base := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "base-stale-exchange"}
	dispatch := impactEvidenceDispatch("inv-stale-exchange", head, contracts.AssessChangeImpactWithEvidenceCall{
		Repository:    contracts.SnapshotSelection{SnapshotKey: "head-selector"},
		Targets:       modelvalue.List[string]{"A"},
		Kind:          contracts.ImpactChangeKindCompleted,
		CompletedBase: &contracts.SnapshotSelection{SnapshotKey: "base-selector"},
	})
	dispatch.CompletedBaseScope = &base
	dependencies := brokercontracts.RepositoryEvidence{Elements: modelvalue.List[string]{"A", "B"}, Relations: modelvalue.List[brokercontracts.ImpactRelation]{impactEvidenceRelation("ab", "A", "B")}}
	requestCount := 0
	_, reply, err := runImpactEvidenceOwnerTest(t, dispatch, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		requestCount++
		if requestCount == 1 {
			generation := "graph-head-stale-exchange"
			return impactSnapshotResponse(call, generation, dependencies)
		}
		generation, baseGeneration := "graph-head-stale-exchange", "graph-base-stale-exchange"
		stale := &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "replayed"}
		return &brokercontracts.RepositoryEvidenceResult{
			Scope: call.Scope, Exchange: stale, GraphGeneration: &generation,
			Uc12: brokercontracts.CompletedImpactComparison{Base: base, BaseGraphGeneration: &baseGeneration, Delta: &brokercontracts.ObservedImpactDelta{}, DisputedRelations: modelvalue.List[string]{"ab"}},
		}
	})
	if err != nil {
		t.Fatalf("UC12 evidence owner: %v", err)
	}
	if reply.BaseSnapshotId != nil || !reply.Incomplete || !slices.Contains(reply.UnresolvedChangeEvidence, "completed change comparison unavailable") ||
		!reflect.DeepEqual(reply.Downstream, modelvalue.List[codecontracts.ImpactPath]{{Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"}}}) {
		t.Fatalf("owner used a completed result assigned to another exchange: %+v", reply)
	}
}

func TestRunImpactEvidenceOwnerWithholdsRepeatedProposalPremisesAndContestedEdges(t *testing.T) {
	scope := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head-r3"}
	proposal := &contracts.ProposedImpactFacts{
		RemovedRelations: modelvalue.List[string]{"ab", "ab"},
		AddedRelations: modelvalue.List[contracts.ProposedImpactRelation]{
			{Identity: "ab", Origin: "A", Affected: "C"},
			{Identity: "ab", Origin: "A", Affected: "D"},
		},
	}
	dispatch := impactEvidenceDispatch("inv-repeated-proposal", scope, contracts.AssessChangeImpactWithEvidenceCall{
		Repository: contracts.SnapshotSelection{SnapshotKey: "opaque-head"}, Targets: modelvalue.List[string]{"A"},
		Kind: contracts.ImpactChangeKindProposed, Proposal: proposal,
	})
	dependencies := brokercontracts.RepositoryEvidence{Elements: modelvalue.List[string]{"A", "B", "C", "D"}, Relations: modelvalue.List[brokercontracts.ImpactRelation]{impactEvidenceRelation("ab", "A", "B")}}
	_, reply, err := runImpactEvidenceOwnerTest(t, dispatch, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		generation := "graph-head-r3"
		return impactSnapshotResponse(call, generation, dependencies)
	})
	if err != nil {
		t.Fatalf("UC12 evidence owner: %v", err)
	}
	if reply.AppliedProposal == nil || len(reply.AppliedProposal.RemovedRelations) != 0 || len(reply.AppliedProposal.AddedRelations) != 0 ||
		!reply.Incomplete || !slices.Contains(reply.UnresolvedChangeEvidence, "proposed relation supersession is repeated or unobserved: ab") ||
		!slices.Contains(reply.UnresolvedChangeEvidence, "proposed relation identity is repeated: ab") ||
		!reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"A"}) || len(reply.Downstream) != 0 {
		t.Fatalf("repeated proposal facts were not withheld with their contested edge: %+v", reply)
	}
}

func TestRunImpactEvidenceOwnerRequiresTheFeatureFlag(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "0")
	dispatch := impactEvidenceDispatch("inv-flag-off", brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head"}, contracts.AssessChangeImpactWithEvidenceCall{
		Repository: contracts.SnapshotSelection{SnapshotKey: "opaque"}, Targets: modelvalue.List[string]{"A"}, Kind: contracts.ImpactChangeKindProposed,
	})
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall, 1)
	staged := make(chan *brokercontracts.StagedWorkflowResult)
	err := codeevidence.RunImpactEvidenceOwner(context.Background(), brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatches, Staged: staged, RepositoryRequest: requests,
	})
	if err == nil || len(requests) != 0 || len(staged) != 0 {
		t.Fatalf("feature-off UC12 owner result = %v requests=%d staged=%d", err, len(requests), len(staged))
	}
}

func TestLegacyAndUC11OwnersRejectTypedUC12EvidenceRequests(t *testing.T) {
	dispatch := impactEvidenceDispatch("inv-cross-route", brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "head"}, contracts.AssessChangeImpactWithEvidenceCall{
		Repository: contracts.SnapshotSelection{SnapshotKey: "opaque"}, Targets: modelvalue.List[string]{"A"}, Kind: contracts.ImpactChangeKindProposed,
	})
	for _, run := range []struct {
		name string
		fn   func(context.Context, brokercontracts.WorkflowDispatchPort) error
	}{
		{name: "legacy UC12", fn: codeevidence.RunImpactOwner},
		{name: "UC11", fn: codeevidence.RunTestSelectionOwner},
	} {
		t.Run(run.name, func(t *testing.T) {
			dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
			dispatches <- dispatch
			close(dispatches)
			err := run.fn(context.Background(), brokercontracts.WorkflowDispatchPort{Dispatch: dispatches, Staged: make(chan *brokercontracts.StagedWorkflowResult, 1)})
			if err == nil {
				t.Fatal("owner accepted a typed UC12 call on another route")
			}
		})
	}
}

func runImpactEvidenceOwnerTest(t *testing.T, dispatch brokercontracts.WorkflowDispatch, respond func(*brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult) ([]brokercontracts.RepositoryEvidenceCall, contracts.ChangeImpactEvidenceReply, error) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	close(dispatches)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall)
	responses := make(chan *brokercontracts.RepositoryEvidenceResult)
	staged := make(chan *brokercontracts.StagedWorkflowResult)
	port := brokercontracts.WorkflowDispatchPort{Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: responses}
	done := make(chan error, 1)
	go func() { done <- codeevidence.RunImpactEvidenceOwner(ctx, port) }()

	var observed []brokercontracts.RepositoryEvidenceCall
	for {
		select {
		case call := <-requests:
			if call == nil {
				t.Fatal("UC12 owner sent a nil repository request")
			}
			call.Exchange = &brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: fmt.Sprintf("repo-%d", len(observed)+1)}
			observed = append(observed, *call)
			result := respond(call)
			if result == nil {
				t.Fatal("test response callback returned nil")
			}
			select {
			case responses <- result:
			case <-ctx.Done():
				return observed, contracts.ChangeImpactEvidenceReply{}, ctx.Err()
			}
		case result := <-staged:
			if result == nil {
				return observed, contracts.ChangeImpactEvidenceReply{}, errors.New("owner staged a nil result")
			}
			reply, ok := result.Reply.(contracts.ChangeImpactEvidenceReply)
			if !ok {
				return observed, contracts.ChangeImpactEvidenceReply{}, fmt.Errorf("owner staged %T, want typed UC12 reply", result.Reply)
			}
			select {
			case err := <-done:
				return observed, reply, err
			case <-ctx.Done():
				return observed, reply, ctx.Err()
			}
		case err := <-done:
			return observed, contracts.ChangeImpactEvidenceReply{}, err
		case <-ctx.Done():
			return observed, contracts.ChangeImpactEvidenceReply{}, ctx.Err()
		}
	}
}

func impactEvidenceDispatch(invocation string, head brokercontracts.EvidenceScope, request contracts.AssessChangeImpactWithEvidenceCall) brokercontracts.WorkflowDispatch {
	return brokercontracts.WorkflowDispatch{
		InvocationId: invocation,
		Caller:       contracts.AuthenticatedCaller{PrincipalId: "agent-1", ProjectId: head.ProjectId, Role: contracts.CallerRoleAgent},
		Request:      request, RepositoryEvidenceScope: &head,
	}
}

func impactSnapshotResponse(call *brokercontracts.RepositoryEvidenceCall, generation string, dependencies brokercontracts.RepositoryEvidence) *brokercontracts.RepositoryEvidenceResult {
	return &brokercontracts.RepositoryEvidenceResult{
		Scope: call.Scope, Exchange: call.Exchange, GraphGeneration: &generation,
		Dependencies: &dependencies, Uc12: brokercontracts.ImpactSnapshotObservation{},
	}
}

func impactEvidenceRelation(identity, origin, affected string) brokercontracts.ImpactRelation {
	return brokercontracts.ImpactRelation{Identity: identity, Origin: origin, Affected: &affected}
}

func TestImpactQualificationPreservesIndependentPaths(t *testing.T) {
	head := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "h"}
	base := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "b"}
	for _, variant := range []string{"duplicate removal", "wrong base", "wrong mode", "changed generation", "removed endpoint", "repeated endpoint", "mismatched head"} {
		t.Run(variant, func(t *testing.T) {
			q := contracts.AssessChangeImpactWithEvidenceCall{Repository: contracts.SnapshotSelection{SnapshotKey: "current"}, Targets: []string{"A"}, Kind: contracts.ImpactChangeKindCompleted, CompletedBase: &contracts.SnapshotSelection{SnapshotKey: "prior"}}
			d := impactEvidenceDispatch("independent", head, q)
			d.CompletedBaseScope = &base
			if variant == "duplicate removal" {
				q.Kind = contracts.ImpactChangeKindProposed
				q.CompletedBase = nil
				q.Proposal = &contracts.ProposedImpactFacts{RemovedElements: []string{"X", "X"}}
				d.Request = q
				d.CompletedBaseScope = nil
			}
			graph := brokercontracts.RepositoryEvidence{Elements: []string{"A", "X", "Y"}, Relations: []brokercontracts.ImpactRelation{impactEvidenceRelation("ax", "A", "X"), impactEvidenceRelation("xy", "X", "Y")}}
			_, r, err := runImpactEvidenceOwnerTest(t, d, func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
				if _, ok := call.Uc12.(brokercontracts.ReadImpactSnapshot); ok {
					g := "g"
					if variant == "changed generation" {
						g = "g "
					}
					return impactSnapshotResponse(call, g, graph)
				}
				c := brokercontracts.CompletedImpactComparison{Base: base, Delta: &brokercontracts.ObservedImpactDelta{}, BaseGraphGeneration: new("b"), DisputedRelations: []string{"ax"}}
				result := &brokercontracts.RepositoryEvidenceResult{Scope: head, Exchange: call.Exchange, GraphGeneration: new("g"), Gaps: []string{"DO-NOT-USE"}}
				switch variant {
				case "wrong base":
					c.Base.SnapshotId = "other"
				case "wrong mode":
					result.Uc12 = brokercontracts.ImpactSnapshotObservation{}
					return result
				case "mismatched head":
					result.GraphGeneration = new("stale")
				case "removed endpoint", "repeated endpoint":
					c.DisputedRelations = nil
					c.Delta.RemovedElements = []string{"X"}
					if variant == "repeated endpoint" {
						c.Delta.RemovedElements = append(c.Delta.RemovedElements, "X")
					}
					result.Gaps = nil
				}
				result.Uc12 = c
				return result
			})
			if err != nil {
				t.Fatal(err)
			}
			if variant == "removed endpoint" || variant == "repeated endpoint" {
				if len(r.Downstream) != 0 || !slices.Equal(r.Direct, []string{"A", "X"}) || r.Incomplete {
					t.Fatalf("removed element still supports paths: %+v", r)
				}
				return
			}
			if !r.Incomplete || len(r.Downstream) != 2 || r.Downstream[1].Effect != "Y" || r.BaseSnapshotId != nil || len(r.UnresolvedChangeEvidence) == 0 || strings.Contains(fmt.Sprint(r.UnresolvedChangeEvidence), "DO-NOT-USE") {
				t.Fatalf("invalid evidence altered retained paths or gaps: %+v", r)
			}
		})
	}
}

func TestRunImpactEvidenceOwnerUnresolvedSnapshot(t *testing.T) {
	d := impactEvidenceDispatch("unresolved", brokercontracts.EvidenceScope{ProjectId: "p"}, contracts.AssessChangeImpactWithEvidenceCall{Repository: contracts.SnapshotSelection{SnapshotKey: "not-resolved"}, Kind: contracts.ImpactChangeKindProposed, Targets: []string{"A"}})
	d.RepositoryEvidenceScope = nil
	reads, r, err := runImpactEvidenceOwnerTest(t, d, func(*brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
		t.Fatal("unresolved selection reached provider")
		return nil
	})
	if err != nil || len(reads) != 0 || !r.Incomplete || r.SnapshotId != nil || !slices.Equal(r.UnresolvedTargets, []string{"A"}) || !slices.Contains(r.UnresolvedChangeEvidence, "repository snapshot evidence unavailable") {
		t.Fatalf("lost target or unavailable scope: %+v %v", r, err)
	}
}

func TestRunImpactEvidenceOwnerReplacesOnlyNamedRelation(t *testing.T) {
	head := brokercontracts.EvidenceScope{ProjectId: "p", SnapshotId: "head"}
	graph := brokercontracts.RepositoryEvidence{Elements: []string{"A", "B", "C"}, Relations: []brokercontracts.ImpactRelation{impactEvidenceRelation("ab", "A", "B")}}
	for _, id := range []string{"ab", "ac"} {
		t.Run(id, func(t *testing.T) {
			replacement := contracts.ProposedImpactReplacement{Supersedes: "ab", Replacement: contracts.ProposedImpactRelation{Identity: id, Origin: "A", Affected: "C"}}
			q := contracts.AssessChangeImpactWithEvidenceCall{Repository: contracts.SnapshotSelection{SnapshotKey: "selected"}, Kind: contracts.ImpactChangeKindProposed, Targets: []string{"A"}, Proposal: &contracts.ProposedImpactFacts{Replacements: []contracts.ProposedImpactReplacement{replacement}}}
			_, r, err := runImpactEvidenceOwnerTest(t, impactEvidenceDispatch("replace", head, q), func(call *brokercontracts.RepositoryEvidenceCall) *brokercontracts.RepositoryEvidenceResult {
				return impactSnapshotResponse(call, "generation", graph)
			})
			if err != nil || r.Incomplete || r.AppliedProposal == nil || !slices.Equal(r.AppliedProposal.Replacements, []contracts.ProposedImpactReplacement{replacement}) || len(r.Downstream) != 1 || r.Downstream[0].Effect != "C" || !slices.Equal(r.Downstream[0].RelationIds, []string{id}) {
				t.Fatalf("replacement not reflected: %+v %v", r, err)
			}
		})
	}
}
