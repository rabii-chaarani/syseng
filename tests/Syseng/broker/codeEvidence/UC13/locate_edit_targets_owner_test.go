package verification_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	codeevidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestVCUC1301StagesExactTargetsAfterRepositoryEvidence(t *testing.T) {
	intent := codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer", "renderer"}}
	dispatch, scope := uc13Dispatch(intent)
	targets := modelvalue.List[brokercontracts.EditEvidence]{
		{EditRole: "writer", QualifiedName: "core::parse", Location: "src/core/parser.go:12", Relevance: "change syntax"},
		{EditRole: "renderer", QualifiedName: "text::render", Location: "src/text/render.go:3", Relevance: "render new syntax"},
	}
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "gateway-request"}
	reply, call := runUC13Owner(t, dispatch, scope, brokercontracts.RepositoryEvidenceResult{EditTargets: targets, Exchange: &exchange})
	if call.UseCaseId != "UC13" || !slices.Equal(call.Selection, intent.RequiredRoles) || call.Scope != scope || call.Exchange == nil || *call.Exchange != exchange {
		t.Fatalf("repository request = %#v", call)
	}
	if !reply.Complete || !slices.Equal(reply.Targets, targets) || len(reply.Gaps) != 0 {
		t.Fatalf("edit reply = %#v, want complete exact targets", reply)
	}
}

func TestVCUC1302RetainsPartialTargetsAndClarification(t *testing.T) {
	intent := codecontracts.EditIntent{
		RequiredRoles: modelvalue.List[string]{"writer", "renderer"},
		OpenQuestions: modelvalue.List[string]{"which output format?"},
	}
	dispatch, scope := uc13Dispatch(intent)
	writer := brokercontracts.EditEvidence{EditRole: "writer", QualifiedName: "core::parse", Location: "src/core/parser.go:12", Relevance: "change syntax"}
	ambiguousA := brokercontracts.EditEvidence{EditRole: "renderer", QualifiedName: "text::render", Location: "src/text/render.go:3", Relevance: "render new syntax"}
	ambiguousB := brokercontracts.EditEvidence{EditRole: "renderer", QualifiedName: "text::renderLegacy", Location: "src/text/legacy.go:8", Relevance: "render new syntax"}
	reply, _ := runUC13Owner(t, dispatch, scope, brokercontracts.RepositoryEvidenceResult{
		EditTargets: modelvalue.List[brokercontracts.EditEvidence]{writer, ambiguousA, ambiguousB},
	})
	if reply.Complete || !slices.Equal(reply.Targets, modelvalue.List[brokercontracts.EditEvidence]{writer}) {
		t.Fatalf("partial edit reply = %#v", reply)
	}
	if !slices.Contains(reply.Gaps, "renderer") || !slices.Contains(reply.Gaps, "which output format?") {
		t.Fatalf("partial reply gaps = %v, want ambiguous role and open question", reply.Gaps)
	}
}

func TestVCUC1302FreshClarificationUsesRelocatedEvidence(t *testing.T) {
	intent := codecontracts.EditIntent{
		RequiredRoles: modelvalue.List[string]{"writer"},
		OpenQuestions: modelvalue.List[string]{"which output format?"},
	}
	dispatch, scope := uc13Dispatch(intent)
	old := brokercontracts.EditEvidence{EditRole: "writer", QualifiedName: "core::parse", Location: "src/core/parser.go:12", Relevance: "change syntax"}
	first, _ := runUC13Owner(t, dispatch, scope, brokercontracts.RepositoryEvidenceResult{
		EditTargets: modelvalue.List[brokercontracts.EditEvidence]{old},
	})
	if first.Complete || !slices.Contains(first.Gaps, "which output format?") {
		t.Fatalf("open-question reply = %#v", first)
	}

	clarified := codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}}
	secondDispatch, secondScope := uc13Dispatch(clarified)
	secondDispatch.InvocationId = "invocation-2"
	if secondScope != scope {
		t.Fatalf("test scopes differ: %#v and %#v", scope, secondScope)
	}
	relocated := brokercontracts.EditEvidence{EditRole: "writer", QualifiedName: "core::parse", Location: "src/new/parser.go:40", Relevance: "change syntax"}
	second, _ := runUC13Owner(t, secondDispatch, secondScope, brokercontracts.RepositoryEvidenceResult{
		EditTargets: modelvalue.List[brokercontracts.EditEvidence]{relocated},
	})
	if !second.Complete || !slices.Equal(second.Targets, modelvalue.List[brokercontracts.EditEvidence]{relocated}) {
		t.Fatalf("clarified reply = %#v, want only relocated evidence", second)
	}
}

func TestUC13OwnerWithholdsIncompleteRoleEvidence(t *testing.T) {
	intent := codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer", "renderer"}}
	dispatch, scope := uc13Dispatch(intent)
	malformed := brokercontracts.EditEvidence{EditRole: "writer"}
	writer := brokercontracts.EditEvidence{EditRole: "writer", QualifiedName: "core::parse", Location: "src/core/parser.go:12", Relevance: "change syntax"}
	renderer := brokercontracts.EditEvidence{EditRole: "renderer", QualifiedName: "text::render", Location: "src/text/render.go:3", Relevance: "render new syntax"}
	for _, test := range []struct {
		name    string
		targets modelvalue.List[brokercontracts.EditEvidence]
	}{
		{name: "sole malformed candidate", targets: modelvalue.List[brokercontracts.EditEvidence]{malformed, renderer}},
		{name: "valid and incomplete candidates for the same role", targets: modelvalue.List[brokercontracts.EditEvidence]{writer, malformed, renderer}},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply, _ := runUC13Owner(t, dispatch, scope, brokercontracts.RepositoryEvidenceResult{EditTargets: test.targets})
			if reply.Complete || !slices.Equal(reply.Targets, modelvalue.List[brokercontracts.EditEvidence]{renderer}) || !slices.Contains(reply.Gaps, "writer") {
				t.Fatalf("qualified reply = %#v, want writer unresolved and exact renderer retained", reply)
			}
		})
	}
}

func TestUC13OwnerResolvesTheSameIntentAtEachImmutableSnapshot(t *testing.T) {
	intent := codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}}
	for _, test := range []struct{ snapshot, location string }{
		{snapshot: "snapshot-v1", location: "src/core/parser.go:12"},
		{snapshot: "snapshot-v2", location: "src/new/parser.go:40"},
	} {
		t.Run(test.snapshot, func(t *testing.T) {
			dispatch, scope := uc13Dispatch(intent)
			dispatch.InvocationId = test.snapshot
			scope.SnapshotId = test.snapshot
			dispatch.RepositoryEvidenceScope = &scope
			target := brokercontracts.EditEvidence{EditRole: "writer", QualifiedName: "core::parse", Location: test.location, Relevance: "change syntax"}
			reply, call := runUC13Owner(t, dispatch, scope, brokercontracts.RepositoryEvidenceResult{EditTargets: modelvalue.List[brokercontracts.EditEvidence]{target}})
			if call.Scope != scope || !reply.Complete || !slices.Equal(reply.Targets, modelvalue.List[brokercontracts.EditEvidence]{target}) {
				t.Fatalf("snapshot-bound request = %#v, reply = %#v", call, reply)
			}
		})
	}
}

func TestUC13WrongRepositoryScopeCannotReturnStaleTargets(t *testing.T) {
	intent := codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}}
	dispatch, scope := uc13Dispatch(intent)
	stale := brokercontracts.EditEvidence{EditRole: "writer", QualifiedName: "old::writer", Location: "old/path.go:1", Relevance: "stale"}
	wrongScope := scope
	wrongScope.SnapshotId = "previous-snapshot"
	reply, _ := runUC13Owner(t, dispatch, scope, brokercontracts.RepositoryEvidenceResult{
		Scope:       wrongScope,
		EditTargets: modelvalue.List[brokercontracts.EditEvidence]{stale},
	})
	if reply.Complete || len(reply.Targets) != 0 || len(reply.Gaps) == 0 {
		t.Fatalf("wrong-scope reply = %#v, want incomplete without stale targets", reply)
	}
}

func TestUC13OwnerRejectsUnpairedExchanges(t *testing.T) {
	intent := codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}}
	dispatch, scope := uc13Dispatch(intent)
	target := brokercontracts.EditEvidence{EditRole: "writer", QualifiedName: "core::parse", Location: "src/core/parser.go:12", Relevance: "change syntax"}
	exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "gateway-request"}
	mismatched := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "different-request"}
	for _, sample := range []struct {
		name             string
		requestExchange  *brokercontracts.EvidenceExchange
		responseExchange *brokercontracts.EvidenceExchange
	}{
		{name: "request only", requestExchange: &exchange},
		{name: "response only", responseExchange: &exchange},
		{name: "different values", requestExchange: &exchange, responseExchange: &mismatched},
	} {
		t.Run(sample.name, func(t *testing.T) {
			reply, _ := runUC13OwnerWithRequestExchange(t, dispatch, scope, brokercontracts.RepositoryEvidenceResult{
				EditTargets: modelvalue.List[brokercontracts.EditEvidence]{target}, Exchange: sample.responseExchange,
			}, sample.requestExchange)
			if reply.Complete || len(reply.Targets) != 0 {
				t.Fatalf("unpaired exchange returned edit targets: %#v", reply)
			}
		})
	}
}

func TestUC13BoundScopeMustMatchAuthenticatedProject(t *testing.T) {
	dispatch, scope := uc13Dispatch(codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}})
	scope.ProjectId = "another-project"
	dispatch.RepositoryEvidenceScope = &scope
	dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
	dispatches <- dispatch
	requests := make(chan *brokercontracts.RepositoryEvidenceCall)
	err := codeevidence.RunLocateEditTargetsOwner(context.Background(), brokercontracts.WorkflowDispatchPort{
		Dispatch: dispatches, Staged: make(chan *brokercontracts.StagedWorkflowResult),
		RepositoryRequest: requests, RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult),
	})
	if err == nil {
		t.Fatal("owner accepted a repository scope outside the authenticated project")
	}
	select {
	case call := <-requests:
		t.Fatalf("owner requested foreign repository evidence: %#v", call)
	default:
	}
}

func TestUC13OwnerCancellationAndClosedOutboundLanes(t *testing.T) {
	t.Run("pre-cancel leaves ready dispatch queued", func(t *testing.T) {
		dispatch, _ := uc13Dispatch(codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}})
		dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
		dispatches <- dispatch
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := codeevidence.RunLocateEditTargetsOwner(ctx, brokercontracts.WorkflowDispatchPort{Dispatch: dispatches})
		if !errors.Is(err, context.Canceled) || len(dispatches) != 1 {
			t.Fatalf("run error = %v, queued dispatches = %d", err, len(dispatches))
		}
	})

	t.Run("cancel while waiting for dispatch", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			done <- codeevidence.RunLocateEditTargetsOwner(ctx, brokercontracts.WorkflowDispatchPort{
				Dispatch: make(chan brokercontracts.WorkflowDispatch), Staged: make(chan *brokercontracts.StagedWorkflowResult),
			})
		}()
		time.Sleep(10 * time.Millisecond)
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("run error = %v, want cancellation", err)
			}
		case <-time.After(time.Second):
			t.Fatal("owner did not stop waiting after cancellation")
		}
	})

	t.Run("cancel while waiting for repository evidence", func(t *testing.T) {
		dispatch, _ := uc13Dispatch(codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		dispatches := make(chan brokercontracts.WorkflowDispatch)
		requests := make(chan *brokercontracts.RepositoryEvidenceCall)
		done := make(chan error, 1)
		go func() {
			done <- codeevidence.RunLocateEditTargetsOwner(ctx, brokercontracts.WorkflowDispatchPort{
				Dispatch: dispatches, Staged: make(chan *brokercontracts.StagedWorkflowResult),
				RepositoryRequest: requests, RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult),
			})
		}()
		dispatches <- dispatch
		select {
		case <-requests:
		case err := <-done:
			t.Fatalf("owner ended before repository request: %v", err)
		case <-time.After(time.Second):
			t.Fatal("owner did not send the repository request")
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("run error = %v, want cancellation", err)
			}
		case <-time.After(time.Second):
			t.Fatal("owner did not stop waiting for repository evidence")
		}
	})

	t.Run("closed repository request lane", func(t *testing.T) {
		dispatch, _ := uc13Dispatch(codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}})
		dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
		dispatches <- dispatch
		staged := make(chan *brokercontracts.StagedWorkflowResult)
		requests := make(chan *brokercontracts.RepositoryEvidenceCall)
		close(requests)
		err := codeevidence.RunLocateEditTargetsOwner(context.Background(), brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, RepositoryRequest: requests,
			RepositoryEvidence: make(chan *brokercontracts.RepositoryEvidenceResult),
		})
		if err == nil {
			t.Fatal("owner accepted a closed repository request lane")
		}
	})

	t.Run("closed staged reply lane", func(t *testing.T) {
		dispatch, scope := uc13Dispatch(codecontracts.EditIntent{RequiredRoles: modelvalue.List[string]{"writer"}})
		dispatches := make(chan brokercontracts.WorkflowDispatch, 1)
		dispatches <- dispatch
		staged := make(chan *brokercontracts.StagedWorkflowResult)
		close(staged)
		requests := make(chan *brokercontracts.RepositoryEvidenceCall)
		evidence := make(chan *brokercontracts.RepositoryEvidenceResult)
		done := make(chan error, 1)
		go func() {
			done <- codeevidence.RunLocateEditTargetsOwner(context.Background(), brokercontracts.WorkflowDispatchPort{
				Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: evidence,
			})
		}()
		call := <-requests
		exchange := brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: "gateway-request"}
		call.Exchange = &exchange
		generation := "graph-1"
		evidence <- &brokercontracts.RepositoryEvidenceResult{Scope: scope, Exchange: &exchange, GraphGeneration: &generation}
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("owner accepted a closed staged reply lane")
			}
		case <-time.After(time.Second):
			t.Fatal("owner did not report the closed staged reply lane")
		}
	})
}

func runUC13Owner(t *testing.T, dispatch brokercontracts.WorkflowDispatch, scope brokercontracts.EvidenceScope, observation brokercontracts.RepositoryEvidenceResult) (contracts.EditLocationReply, *brokercontracts.RepositoryEvidenceCall) {
	return runUC13OwnerWithRequestExchange(t, dispatch, scope, observation, observation.Exchange)
}

func runUC13OwnerWithRequestExchange(t *testing.T, dispatch brokercontracts.WorkflowDispatch, scope brokercontracts.EvidenceScope, observation brokercontracts.RepositoryEvidenceResult, requestExchange *brokercontracts.EvidenceExchange) (contracts.EditLocationReply, *brokercontracts.RepositoryEvidenceCall) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dispatches := make(chan brokercontracts.WorkflowDispatch)
	staged := make(chan *brokercontracts.StagedWorkflowResult)
	requests := make(chan *brokercontracts.RepositoryEvidenceCall)
	evidence := make(chan *brokercontracts.RepositoryEvidenceResult)
	done := make(chan error, 1)
	go func() {
		done <- codeevidence.RunLocateEditTargetsOwner(ctx, brokercontracts.WorkflowDispatchPort{
			Dispatch: dispatches, Staged: staged, RepositoryRequest: requests, RepositoryEvidence: evidence,
		})
	}()
	dispatches <- dispatch
	var call *brokercontracts.RepositoryEvidenceCall
	select {
	case call = <-requests:
	case err := <-done:
		t.Fatalf("owner ended before repository request: %v", err)
	case <-ctx.Done():
		t.Fatal("owner did not request repository evidence")
	}
	request := dispatch.Request.(contracts.LocateEditTargets)
	if call.Scope != scope || call.UseCaseId != "UC13" || !slices.Equal(call.Selection, request.Intent.RequiredRoles) {
		t.Fatalf("repository call = %#v", call)
	}
	if requestExchange != nil {
		exchange := *requestExchange
		call.Exchange = &exchange
	}
	if observation.Scope == (brokercontracts.EvidenceScope{}) {
		observation.Scope = scope
	}
	if observation.GraphGeneration == nil {
		generation := "graph-1"
		observation.GraphGeneration = &generation
	}
	select {
	case early := <-staged:
		t.Fatalf("owner staged a reply before repository evidence: %#v", early)
	case <-time.After(10 * time.Millisecond):
	}
	evidence <- &observation
	var stagedResult *brokercontracts.StagedWorkflowResult
	select {
	case stagedResult = <-staged:
	case err := <-done:
		t.Fatalf("owner ended before staging a reply: %v", err)
	case <-ctx.Done():
		t.Fatal("owner did not stage a reply")
	}
	if stagedResult == nil || len(stagedResult.Effects) != 0 {
		t.Fatalf("staged result = %#v, want reply only", stagedResult)
	}
	reply, ok := stagedResult.Reply.(contracts.EditLocationReply)
	if !ok {
		t.Fatalf("staged reply type = %T, want EditLocationReply", stagedResult.Reply)
	}
	select {
	case extra := <-requests:
		t.Fatalf("owner issued an extra repository request: %#v", extra)
	default:
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("owner returned error after staging: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("owner did not return after staging")
	}
	return reply, call
}

func uc13Dispatch(intent codecontracts.EditIntent) (brokercontracts.WorkflowDispatch, brokercontracts.EvidenceScope) {
	scope := brokercontracts.EvidenceScope{ProjectId: "project-1", SnapshotId: "snapshot-1"}
	return brokercontracts.WorkflowDispatch{
		InvocationId: "invocation-1",
		Caller: contracts.AuthenticatedCaller{
			PrincipalId: "agent-1", Role: contracts.CallerRoleAgent, ProjectId: scope.ProjectId,
		},
		Request: contracts.LocateEditTargets{
			Repository: contracts.SnapshotSelection{SnapshotKey: "repository-key"},
			Intent:     intent,
		},
		RepositoryEvidenceScope: &scope,
	}, scope
}
